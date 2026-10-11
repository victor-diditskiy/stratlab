// trade_stream_provider.go — TradeStreamProvider: поток сделок счёта (t-34, фаза 2, task-2.2, треб. 8/13,
// AC-HAPPY-STREAM.9). По образцу OrderStreamProvider (поток заявок): владение стрима — на уровне ПРОЦЕССА
// (потребитель — трейд-лента, а не робот), стрим поднимается ОДИН раз при старте процесса (Start), гасится
// при остановке (Stop). НЕ использует owner/refcount по роботам.
//   - один поток на счёт (один процесс — один счёт, B5; провайдер держит карту accounts для общности);
//   - per-счёт ctx/cancel, reconnect/backoff ≤ MaxAttempts, потеря потока → единый PROCESS-WIDE onLost;
//   - Subscribe/Unsubscribe через очередь/воркера на подписчика (events.AccountTradeSubscriber);
//   - Stop/IsRunning по аналогии с ценовым/заявочным слоем.
//
// Провайдер сам управляет reconnect'ом: вендорный finam-стрим сделок (TradeStream) на транзиентных ошибках
// переподключается внутри, а терминальный выход (shouldTerminate) приводит к закрытию канала событий
// адаптером — провайдер по закрытому каналу делает reconnect ≤ MaxAttempts с нарастающим backoff;
// при исчерпании — onLost (process-wide) + метрики (AC-ERR-STREAM.1).
package order_stream

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TradeStreaming — транспорт потока сделок счёта (прод: finam-адаптер RealTradeStreaming; тест: мок).
// NewTradeStream открывает поток сделок счёта accountID и возвращает handle для Start/Close + канал
// событий. Канал закрывается на терминальном выходе стрима (shouldTerminate) или Close — провайдер
// по закрытию канала переподключается (reconnect ≤ MaxAttempts).
type TradeStreaming interface {
	NewTradeStream(ctx context.Context, accountID string) (TradeStreamHandle, <-chan *events.TradeEvent)
}

// TradeStreamHandle — управление одним открытым потоком сделок счёта.
type TradeStreamHandle interface {
	Start()
	Close()
}

// TradeStreamMetrics — метрики стрима сделок (t-34, фаза 2; AC-HAPPY-STREAM.9): атрибуция accountID
// (потеря стрима account-wide, а не per-робот — овнеров/роботов нет). Реализация —
// monitoring.TradeStreamMetrics (проводка setter'ом); по умолчанию no-op.
type TradeStreamMetrics interface {
	StreamLost(accountID string)
	StreamReconnected(accountID string)
	StreamReconnectExhausted(accountID string)
}

// nopTradeStreamMetrics — пустая реализация метрик по умолчанию.
type nopTradeStreamMetrics struct{}

func (nopTradeStreamMetrics) StreamLost(string)               {}
func (nopTradeStreamMetrics) StreamReconnected(string)        {}
func (nopTradeStreamMetrics) StreamReconnectExhausted(string) {}

// TradeLivePassObserver — t-53 (phase-2 task-2.2, REQ-017/019, CON-011): наблюдатель жизненного
// цикла live-сессий стрима сделок. Каждая сессия (старт Start / успешный reconnect) — НОВЫЙ source
// pass с новым generation_id; конец сессии фиксирует outcome: штатная остановка — completed,
// исчерпание reconnect — failed. Реализация — raw_intake (durable реестр source passes); nil —
// provenance-проходы не ведутся (провязка DI — task-4.2).
type TradeLivePassObserver interface {
	OnLiveSessionStart(ctx context.Context, accountID string)
	OnLiveSessionEnd(accountID string, outcome store.RawPassOutcome)
}

// defaultTradeReconnect — параметры переподключения стрима сделок по умолчанию (как у заявок).
var defaultTradeReconnect = ReconnectConfig{
	InitialBackoff: time.Second,
	MaxBackoff:     30 * time.Second,
	MaxAttempts:    5,
}

// tradeStreamOption — функциональная опция конструктора NewTradeStreamProvider.
type tradeStreamOption func(*TradeStreamProvider)

// WithTradeReconnect — задаёт ReconnectConfig (наследуется в каждый account-стрим при Start).
func WithTradeReconnect(cfg ReconnectConfig) tradeStreamOption {
	return func(p *TradeStreamProvider) { p.cfg = cfg }
}

// WithTradeClock — инъектируемый таймер (форма time.After) для детерминированного reconnect-теста;
// nil-значение по умолчанию = time.After. Ожидание backoff отменяемо (select с ctx.Done).
func WithTradeClock(after func(time.Duration) <-chan time.Time) tradeStreamOption {
	return func(p *TradeStreamProvider) { p.after = after }
}

// WithTradeLogger — задаёт процессный zap-логгер (nil по умолчанию = zap.NewNop).
func WithTradeLogger(l *zap.Logger) tradeStreamOption {
	return func(p *TradeStreamProvider) { p.logger = l }
}

// tradeStream — состояние одного потока сделок счёта (key = accountID).
type tradeStream struct {
	provider  *TradeStreamProvider
	accountID string

	ctx    context.Context // дочерний; отмена = Stop/исчерпание → выход
	cancel context.CancelFunc

	stream TradeStreamHandle
	evChan <-chan *events.TradeEvent

	subscribers []*tradeSubQueue
	onLost      func()
	// onReconnected — (t-34/8.2): ре-арм readiness-флага TradeStreamOK при успешном переподключении стрима
	// сделок (DI провязывает SetTradeStreamOK(true)). nil → no-op.
	onReconnected func()
	mu            sync.RWMutex

	cfg               ReconnectConfig
	backoff           time.Duration
	reconnectAttempts int
	streamClosed      bool
	stopped           bool
	after             func(time.Duration) <-chan time.Time

	wg sync.WaitGroup
}

// tradeSubQueue — очередь/воркер одного подписчика на один stream сделок.
type tradeSubQueue struct {
	subscriber events.AccountTradeSubscriber
	queue      chan *events.TradeEvent
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// TradeStreamProvider — общий слой потока сделок счёта (t-34, фаза 2). Жизнь стрима = жизнь процесса:
// Start при старте, Stop при остановке; НЕ зависит от числа роботов (потребитель — трейд-лента).
// Держит карту accounts для общности (B5: сейчас один счёт на процесс).
type TradeStreamProvider struct {
	client TradeStreaming
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	streams map[string]*tradeStream

	cfg     ReconnectConfig
	after   func(time.Duration) <-chan time.Time
	logger  *zap.Logger
	metrics TradeStreamMetrics

	// livePasses — t-53 (task-2.2): наблюдатель live-сессий (generation per pass/reconnect, CON-011).
	// nil до SetLivePassObserver (DI task-4.2) — provenance-проходы не ведутся.
	livePasses TradeLivePassObserver

	handler events.AccountTradeSubscriber
	// onReconnected — единый process-wide колбэк успешного переподключения (t-34/8.2, ре-арм TradeStreamOK);
	// применяется к стримам при их создании (SetOnReconnected обновляет уже существующие).
	onReconnected func()
}

// NewTradeStreamProvider создаёт провайдер потока сделок счёта поверх транспорта client.
func NewTradeStreamProvider(client TradeStreaming, opts ...tradeStreamOption) *TradeStreamProvider {
	ctx, cancel := context.WithCancel(context.Background())
	p := &TradeStreamProvider{
		client:  client,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(map[string]*tradeStream),
		cfg:     defaultTradeReconnect,
		logger:  zap.NewNop(),
		metrics: nopTradeStreamMetrics{},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// SetTradeStreamMetrics подключает метрики стрима сделок (t-34, фаза 2). nil — no-op. Идемпотентно.
func (p *TradeStreamProvider) SetTradeStreamMetrics(m TradeStreamMetrics) {
	if m != nil {
		p.metrics = m
	}
}

// SetLivePassObserver подключает наблюдателя live-сессий (t-53, task-2.2; DI — task-4.2): каждая
// live-сессия стрима (Start/успешный reconnect) получит свой source pass с новым generation_id
// (CON-011). Идемпотентно; nil — no-op.
func (p *TradeStreamProvider) SetLivePassObserver(o TradeLivePassObserver) {
	if o == nil {
		return
	}
	p.mu.Lock()
	p.livePasses = o
	p.mu.Unlock()
}

// observeLiveSessionStart уведомляет наблюдателя о новой live-сессии (t-53, task-2.2).
func (p *TradeStreamProvider) observeLiveSessionStart(ctx context.Context, accountID string) {
	p.mu.Lock()
	obs := p.livePasses
	p.mu.Unlock()
	if obs != nil {
		obs.OnLiveSessionStart(ctx, accountID)
	}
}

// observeLiveSessionEnd фиксирует у наблюдателя исход завершённой live-сессии (t-53, task-2.2).
func (p *TradeStreamProvider) observeLiveSessionEnd(accountID string, outcome store.RawPassOutcome) {
	p.mu.Lock()
	obs := p.livePasses
	p.mu.Unlock()
	if obs != nil {
		obs.OnLiveSessionEnd(accountID, outcome)
	}
}

// SetLogger задаёт процессный логгер поздней проводки. Идемпотентно; nil → no-op.
func (p *TradeStreamProvider) SetLogger(l *zap.Logger) {
	if l == nil {
		l = zap.NewNop()
	}
	p.logger = l
}

// SetTradeHandler регистрирует процессный обработчик сделок счёта (трейд-лента) и ОДИН раз подписывает
// его на активные стримы. Хендлер — account-wide (слушает сделки всех роботов счёта и атрибуирует по
// связи order_id/local finam_orders с фолбэком на метку), поэтому его подписка НЕ принадлежит конкретному
// роботу: устанавливается здесь, на уровне процесса. Идемпотентно; nil → no-op. Новые стримы, создаваемые
// Start после регистрации, подхватывают хендлер автоматически.
func (p *TradeStreamProvider) SetTradeHandler(h events.AccountTradeSubscriber) {
	if h == nil {
		return
	}
	p.mu.Lock()
	p.handler = h
	streams := make([]*tradeStream, 0, len(p.streams))
	for _, s := range p.streams {
		if !s.stopped {
			streams = append(streams, s)
		}
	}
	p.mu.Unlock()
	for _, s := range streams {
		p.subscribeToStream(s, h)
		p.logger.Info("обработчик сделок счёта подписан (process-level)", zap.String("account", s.accountID))
	}
}

// SetOnReconnected подключает единый process-wide колбэк успешного переподключения стрима сделок
// (t-34/8.2): ре-арм TradeStreamOK (DI конфигурирует). Применяется и к уже запущенным стримам.
func (p *TradeStreamProvider) SetOnReconnected(fn func()) {
	p.mu.Lock()
	p.onReconnected = fn
	streams := make([]*tradeStream, 0, len(p.streams))
	for _, s := range p.streams {
		streams = append(streams, s)
	}
	p.mu.Unlock()
	for _, s := range streams {
		s.mu.Lock()
		s.onReconnected = fn
		s.mu.Unlock()
	}
}

// Start поднимает поток сделок счёта accountID на ЖИЗНЬ ПРОЦЕССА (потребитель — трейд-лента, а не робот;
// refcount овнеров отсутствует). Идемпотентно: повторный Start того же счёта — no-op (onLost обновляется),
// новый стрим не создаётся. onLost — единый process-wide колбэк потери потока (исчерпание reconnect):
// ре-арм/приостановка трейд-ленты и восстановления. Срок жизни стрима привязан к p.ctx — гасится Stop().
func (p *TradeStreamProvider) Start(accountID string, onLost func()) error {
	p.mu.Lock()
	if p.ctx.Err() != nil {
		p.mu.Unlock()
		return fmt.Errorf("trade stream provider stopped")
	}
	onReconnected := p.onReconnected
	if s, ok := p.streams[accountID]; ok && !s.stopped {
		s.mu.Lock()
		s.onLost = onLost
		s.onReconnected = onReconnected
		s.mu.Unlock()
		p.mu.Unlock()
		return nil
	}
	p.mu.Unlock()

	sctx, scancel := context.WithCancel(p.ctx)
	s := &tradeStream{
		provider:      p,
		accountID:     accountID,
		ctx:           sctx,
		cancel:        scancel,
		cfg:           p.cfg,
		backoff:       p.cfg.InitialBackoff,
		after:         p.after,
		onLost:        onLost,
		onReconnected: onReconnected,
	}

	stream, evChan := p.client.NewTradeStream(sctx, accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	stream.Start()

	p.mu.Lock()
	if cur, ok := p.streams[accountID]; ok && !cur.stopped {
		cur.mu.Lock()
		cur.onLost = onLost
		cur.mu.Unlock()
		p.mu.Unlock()
		return nil
	}
	p.streams[accountID] = s
	s.wg.Add(1)
	go s.runReader()
	handler := p.handler
	p.mu.Unlock()

	// t-53 (task-2.2): старт live-сессии — новый source pass с новым generation_id (CON-011).
	// Вызов после регистрации стрима и вне p.mu (запись реестра — блокирующий I/O под локом запрещён).
	p.observeLiveSessionStart(sctx, accountID)

	if handler != nil {
		p.subscribeToStream(s, handler)
		p.logger.Info("обработчик сделок счёта подписан (process-level)", zap.String("account", accountID))
	}
	p.logger.Info("trade stream started", zap.String("account", accountID))
	return nil
}

// Subscribe подписывает subscriber на поток сделок счёта. Стрим обязан быть поднят через Start
// (иначе error). Идемпотентно для одного (subscriber, account).
func (p *TradeStreamProvider) Subscribe(subscriber events.AccountTradeSubscriber, accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима сделок для счёта %s: сначала вызовите Start", accountID)
	}
	s.mu.Lock()
	stopped := s.stopped
	s.mu.Unlock()
	if stopped {
		return fmt.Errorf("стрим сделок %s остановлен", accountID)
	}
	p.subscribeToStream(s, subscriber)
	return nil
}

// subscribeToStream подписывает subscriber на конкретный активный стрим сделок (идемпотентно по identity).
func (p *TradeStreamProvider) subscribeToStream(s *tradeStream, subscriber events.AccountTradeSubscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	for _, sq := range s.subscribers {
		if sq.subscriber == subscriber {
			p.logger.Debug("подписчик уже подписан на сделки счёта (idempotent)",
				zap.String("account", s.accountID), zap.Int("subscribers", len(s.subscribers)))
			return
		}
	}
	sqctx, sqcancel := context.WithCancel(s.ctx)
	sq := &tradeSubQueue{
		subscriber: subscriber,
		queue:      make(chan *events.TradeEvent, 100),
		ctx:        sqctx,
		cancel:     sqcancel,
	}
	s.subscribers = append(s.subscribers, sq)
	sq.wg.Add(1)
	go sq.processQueue()
	p.logger.Info("подписчик подписан на сделки счёта", zap.String("account", s.accountID), zap.Int("subscribers", len(s.subscribers)))
}

// Unsubscribe отписывает подписчика от потока сделок счёта. Очередь не закрывается: processQueue
// завершается по sq.ctx.Done(). При удалении последнего подписчика стрим живёт (общая жизнь процесса).
func (p *TradeStreamProvider) Unsubscribe(subscriber events.AccountTradeSubscriber, accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима сделок для счёта %s", accountID)
	}
	s.mu.Lock()
	for i, sq := range s.subscribers {
		if sq.subscriber == subscriber {
			sq.cancel()
			s.subscribers = append(s.subscribers[:i], s.subscribers[i+1:]...)
			s.mu.Unlock()
			sq.wg.Wait()
			return nil
		}
	}
	s.mu.Unlock()
	return fmt.Errorf("подписчик не найден на %s", accountID)
}

// Stop останавливает один или все стримы (variadic). С аргументом — строгий порядок per-счёт:
// cancel → Close стрима → снять подписчиков → дождаться wg → удалить из карты. Идемпотентно.
// Без аргументов — ВСЕ (полный выход процесса).
func (p *TradeStreamProvider) Stop(accounts ...string) error {
	if len(accounts) == 0 {
		p.cancel()
		p.mu.Lock()
		all := make([]string, 0, len(p.streams))
		for a := range p.streams {
			all = append(all, a)
		}
		p.mu.Unlock()
		for _, a := range all {
			_ = p.Stop(a)
		}
		return nil
	}
	for _, a := range accounts {
		if err := p.stopAccount(a); err != nil {
			return err
		}
	}
	return nil
}

// stopAccount — остановка одного стрима сделок в строгом порядке.
func (p *TradeStreamProvider) stopAccount(accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return nil
	}
	s.cancel()
	s.mu.Lock()
	if !s.streamClosed && s.stream != nil {
		s.stream.Close()
		s.streamClosed = true
	}
	s.stopped = true
	for _, sq := range s.subscribers {
		sq.cancel()
	}
	s.mu.Unlock()

	s.wg.Wait()

	p.mu.Lock()
	delete(p.streams, accountID)
	p.mu.Unlock()

	// t-53 (task-2.2): штатная остановка live-сессии — outcome=completed (CON-011); при исчерпании
	// reconnect исход failed уже зафиксирован в reconnect().
	p.observeLiveSessionEnd(accountID, store.RawPassCompleted)
	return nil
}

// IsRunning — есть ли активный (не остановленный) поток сделок для accountID.
func (p *TradeStreamProvider) IsRunning(accountID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.streams[accountID]
	if !ok {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.stopped
}

func (s *tradeStream) emitLost()        { s.provider.metrics.StreamLost(s.accountID) }
func (s *tradeStream) emitReconnected() { s.provider.metrics.StreamReconnected(s.accountID) }
func (s *tradeStream) emitExhausted()   { s.provider.metrics.StreamReconnectExhausted(s.accountID) }

// runReader — читает события сделок из канала per-счёт.
func (s *tradeStream) runReader() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			s.provider.logger.Info("остановка чтения стрима сделок", zap.String("account", s.accountID))
			return
		case ev, ok := <-s.evChan:
			if !ok {
				if !s.reconnect() {
					return
				}
				continue
			}
			s.mu.Lock()
			s.reconnectAttempts = 0
			s.mu.Unlock()
			// Reader и reconnect последовательны; stamp выполняется до очереди consumer.
			ev = s.provider.captureLiveTrade(s.ctx, s.accountID, ev)
			s.dispatch(ev)
		}
	}
}

// reconnect — перезагрузка стрима сделок per-счёт после разрыва (не более cfg.MaxAttempts). Возвращает
// false, когда переподключение больше не нужно: штатная остановка либо исчерпаны все попытки.
func (s *tradeStream) reconnect() bool {
	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	s.emitLost()

	s.reconnectAttempts++
	if s.reconnectAttempts > s.cfg.MaxAttempts {
		s.provider.logger.Error("исчерпаны попытки переподключения, поток сделок потерян",
			zap.String("account", s.accountID), zap.Int("max_attempts", s.cfg.MaxAttempts))
		s.stopped = true
		s.streamClosed = true
		s.cancel()
		subs := s.subscribers
		s.subscribers = nil
		onLost := s.onLost
		s.mu.Unlock()

		for _, sq := range subs {
			sq.cancel()
			sq.wg.Wait()
		}
		s.provider.removeStream(s.accountID, s)

		s.emitExhausted()
		if onLost != nil {
			onLost()
		}
		// t-53 (task-2.2): live-сессия завершена исчерпанием reconnect — outcome=failed (CON-011).
		s.provider.observeLiveSessionEnd(s.accountID, store.RawPassFailed)
		return false
	}

	s.provider.logger.Warn("канал сделок закрыт, переподключение",
		zap.String("account", s.accountID), zap.Int("attempt", s.reconnectAttempts), zap.Int("max_attempts", s.cfg.MaxAttempts))
	s.streamClosed = true

	delay := s.backoff
	s.backoff = min(s.backoff*2, s.cfg.MaxBackoff)
	after := s.after
	if after == nil {
		after = time.After
	}
	s.mu.Unlock()

	select {
	case <-s.ctx.Done():
		return false
	case <-after(delay):
	}

	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	stream, evChan := s.provider.client.NewTradeStream(s.ctx, s.accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	s.backoff = s.cfg.InitialBackoff
	stream.Start()
	s.emitReconnected()
	// (t-34/8.2): успешное переподключение → ре-арм readiness-флага TradeStreamOK (DI провязывает).
	if s.onReconnected != nil {
		s.onReconnected()
	}
	s.provider.logger.Info("стрим сделок переподключён", zap.String("account", s.accountID))
	s.mu.Unlock()
	// t-53 (task-2.2): успешный reconnect — новая live-сессия → новый source pass с новым
	// generation_id (CON-011). Вызов вне s.mu: запись реестра — блокирующий I/O под локом запрещён.
	s.provider.observeLiveSessionStart(s.ctx, s.accountID)
	return true
}

// removeStream — отцепление стрима из карты при исчерпании reconnect со сверкой идентичности.
func (p *TradeStreamProvider) removeStream(accountID string, s *tradeStream) {
	p.mu.Lock()
	if cur, ok := p.streams[accountID]; ok && cur == s {
		delete(p.streams, accountID)
	}
	p.mu.Unlock()
}

// dispatch — рассылка события ТОЛЬКО подписчикам своего стрима (не веером по всем счётам).
func (s *tradeStream) dispatch(ev *events.TradeEvent) {
	s.mu.RLock()
	subscribers := make([]*tradeSubQueue, len(s.subscribers))
	copy(subscribers, s.subscribers)
	s.mu.RUnlock()
	if len(subscribers) == 0 {
		return
	}
	for _, sq := range subscribers {
		select {
		case sq.queue <- ev:
		case <-sq.ctx.Done():
		}
	}
}

// processQueue — обрабатывает очередь подписчика (горутина на подписчика).
func (sq *tradeSubQueue) processQueue() {
	defer sq.wg.Done()
	for {
		select {
		case <-sq.ctx.Done():
			return
		case ev, ok := <-sq.queue:
			if !ok {
				return
			}
			sq.subscriber.SendTrade(sq.ctx, ev)
		}
	}
}

// Capture необязателен для legacy observer; production gateway фиксирует generation до dispatch.
func (p *TradeStreamProvider) captureLiveTrade(ctx context.Context, accountID string, event *events.TradeEvent) *events.TradeEvent {
	p.mu.Lock()
	observer := p.livePasses
	p.mu.Unlock()
	capture, ok := observer.(interface {
		CaptureLiveTrade(context.Context, string, *events.TradeEvent) *events.TradeEvent
	})
	if !ok {
		return event
	}
	return capture.CaptureLiveTrade(ctx, accountID, event)
}
