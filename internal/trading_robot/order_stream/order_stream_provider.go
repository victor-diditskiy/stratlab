// order_stream_provider.go — OrderStreamProvider: поток заявок счёта (t-32, разд. 4, треб. 23,
// AC-HAPPY-STREAM.1/2, AC-ERR-STREAM.1). Владение стрима — на уровне ПРОЦЕССА (потребитель — position
// manager, а не робот): стрим поднимается ОДИН раз при старте процесса (Start), гасится при остановке
// (Stop). НЕ использует owner/refcount по роботам (в отличие от ценового RealtimePriceCandleProvider,
// где робот подписывает свой движок на цены своего символа — там владение осмысленно).
//   - один поток на счёт (один процесс — один счёт, B5; провайдер держит карту accounts для общности);
//   - per-счёт ctx/cancel, reconnect/backoff ≤ MaxAttempts, потеря потока → единый PROCESS-WIDE onLost;
//   - Subscribe/Unsubscribe через очередь/воркера на подписчика (AccountOrderSubscriber);
//   - Stop/IsRunning по аналогии с ценовым слоем.
//
// Провайдер сам управляет reconnect'ом: вендорный finam-стрим (OrderStream) на транзиентных ошибках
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
)

// OrderStreaming — транспорт потока заявок счёта (прод: finam-адаптер RealOrderStreaming; тест: мок).
// NewOrderStream открывает поток заявок счёта accountID и возвращает handle для Start/Close + канал
// событий. Канал закрывается на терминальном выходе стрима (shouldTerminate) или Close — провайдер
// по закрытию канала переподключается (reconnect ≤ MaxAttempts).
type OrderStreaming interface {
	NewOrderStream(ctx context.Context, accountID string) (OrderStreamHandle, <-chan *events.OrderStateEvent)
}

// OrderStreamHandle — управление одним открытым потоком заявок счёта.
type OrderStreamHandle interface {
	Start()
	Close()
}

// OrderStreamMetrics — метрики стрима заявок (t-32, треб. 30, AC-HAPPY-STREAM.9): атрибуция accountID
// (потеря стрима account-wide, а не per-робот — овнеров/роботов нет). Реализация —
// monitoring.OrderStreamMetrics (проводка setter'ом); по умолчанию no-op.
type OrderStreamMetrics interface {
	StreamLost(accountID string)
	StreamReconnected(accountID string)
	StreamReconnectExhausted(accountID string)
}

// nopOrderStreamMetrics — пустая реализация метрик по умолчанию.
type nopOrderStreamMetrics struct{}

func (nopOrderStreamMetrics) StreamLost(string)              {}
func (nopOrderStreamMetrics) StreamReconnected(string)       {}
func (nopOrderStreamMetrics) StreamReconnectExhausted(string) {}

// defaultOrderReconnect — параметры переподключения стрима заявок по умолчанию (настраиваются
// через WithReconnect, по образцу ценового ReconnectConfig).
var defaultOrderReconnect = ReconnectConfig{
	InitialBackoff: time.Second,
	MaxBackoff:     30 * time.Second,
	MaxAttempts:    5,
}

// ReconnectConfig — параметры переподключения потока заявок.
type ReconnectConfig struct {
	InitialBackoff time.Duration // стартовая пауза перед переподключением
	MaxBackoff     time.Duration // потолок экспоненциальной паузы
	MaxAttempts    int           // максимум попыток переподключения
}

// Option — функциональная опция конструктора NewOrderStreamProvider.
type Option func(*OrderStreamProvider)

// WithReconnect — задаёт ReconnectConfig (наследуется в каждый account-стрим при Start).
func WithReconnect(cfg ReconnectConfig) Option {
	return func(p *OrderStreamProvider) { p.cfg = cfg }
}

// WithClock — инъектируемый таймер (форма time.After) для детерминированного reconnect-теста;
// nil-значение по умолчанию = time.After. Ожидание backoff отменяемо (select с ctx.Done).
func WithClock(after func(time.Duration) <-chan time.Time) Option {
	return func(p *OrderStreamProvider) { p.after = after }
}

// WithLogger — задаёт процессный zap-логгер (nil по умолчанию = zap.NewNop).
func WithLogger(l *zap.Logger) Option {
	return func(p *OrderStreamProvider) { p.logger = l }
}

// accountStream — состояние одного потока заявок счёта (key = accountID).
type accountStream struct {
	provider  *OrderStreamProvider
	accountID string

	ctx    context.Context // дочерний; отмена = Stop/исчерпание → выход
	cancel context.CancelFunc

	stream OrderStreamHandle
	evChan <-chan *events.OrderStateEvent

	// subscribers — подписчики счёта (через очередь/воркера). Хендлер (OrderStreamHandler) — один на
	// процесс; других подписчиков обычно нет.
	// onLost — единый process-wide колбэк потери потока (исчерпание reconnect): ре-арм гейтов всех роботов.
	subscribers []*orderSubQueue
	onLost      func()
	mu          sync.RWMutex // лок стрима (список подписчиков/onLost/reconnect-поля)

	// reconnect per-счёт
	cfg               ReconnectConfig
	backoff           time.Duration
	reconnectAttempts int
	streamClosed      bool
	stopped           bool
	after             func(time.Duration) <-chan time.Time

	wg sync.WaitGroup // горутина runReader этого стрима
}

// orderSubQueue — очередь/воркер одного подписчика на один stream.
type orderSubQueue struct {
	subscriber events.AccountOrderSubscriber
	queue      chan *events.OrderStateEvent
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// OrderStreamProvider — общий слой потока заявок счёта (t-32, треб. 23). Жизнь стрима = жизнь процесса:
// Start при старте, Stop при остановке; НЕ зависит от числа роботов (потребитель — position manager).
// Держит карту accounts для общности (B5: сейчас один счёт на процесс).
type OrderStreamProvider struct {
	client OrderStreaming
	ctx    context.Context
	cancel context.CancelFunc // глобальный стоп ВСЕХ стримов (Stop())

	mu      sync.Mutex
	streams map[string]*accountStream // key = accountID

	cfg     ReconnectConfig
	after   func(time.Duration) <-chan time.Time
	logger  *zap.Logger
	metrics OrderStreamMetrics

	// handler — процессный обработчик заявок счёта (OrderStreamHandler): один на счёт, слушает заявки
	// ВСЕХ роботов и маршрутизирует по метке в сегменты книг. Не принадлежит конкретному роботу, поэтому
	// подписывается ОДИН раз при установлении стрима счёта (SetOrderHandler), а не из per-робот Runner.
	handler events.AccountOrderSubscriber
}

// NewOrderStreamProvider создаёт провайдер потока заявок счёта поверх транспорта client.
func NewOrderStreamProvider(client OrderStreaming, opts ...Option) *OrderStreamProvider {
	ctx, cancel := context.WithCancel(context.Background())
	p := &OrderStreamProvider{
		client:  client,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(map[string]*accountStream),
		cfg:     defaultOrderReconnect,
		logger:  zap.NewNop(),
		metrics: nopOrderStreamMetrics{},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// SetOrderStreamMetrics подключает метрики стрима заявок (t-32, треб. 30, AC-HAPPY-STREAM.9).
// nil — no-op. Идемпотентно; прод-проводка в DI после создания провайдера.
func (p *OrderStreamProvider) SetOrderStreamMetrics(m OrderStreamMetrics) {
	if m != nil {
		p.metrics = m
	}
}

// SetLogger задаёт процессный логгер поздней проводки. Идемпотентно; nil → no-op.
func (p *OrderStreamProvider) SetLogger(l *zap.Logger) {
	if l == nil {
		l = zap.NewNop()
	}
	p.logger = l
}

// SetOrderHandler регистрирует процессный обработчик заявок счёта (OrderStreamHandler) и ОДИН раз
// подписывает его на активные стримы. Хендлер — account-wide (слушает заявки всех роботов счёта и
// маршрутизирует по метке в сегменты книг), поэтому его подписка НЕ принадлежит конкретному роботу:
// устанавливается здесь, на уровне процесса. Идемпотентно; nil → no-op. Новые стримы, создаваемые
// Start после регистрации, подхватывают хендлер автоматически.
func (p *OrderStreamProvider) SetOrderHandler(h events.AccountOrderSubscriber) {
	if h == nil {
		return
	}
	p.mu.Lock()
	p.handler = h
	streams := make([]*accountStream, 0, len(p.streams))
	for _, s := range p.streams {
		if !s.stopped {
			streams = append(streams, s)
		}
	}
	p.mu.Unlock()
	for _, s := range streams {
		p.subscribeToStream(s, h)
		p.logger.Info("обработчик заявок счёта подписан (process-level)",
			zap.String("account", s.accountID))
	}
}

// Start поднимает поток заявок счёта accountID на ЖИЗНЬ ПРОЦЕССА (потребитель — position manager, а не
// робот; refcount овнеров отсутствует). Идемпотентно: повторный Start того же счёта — no-op (onLost
// обновляется), новый стрим не создаётся. onLost — единый process-wide колбэк потери потока (исчерпание
// reconnect): ре-арм гейтов reconciled ВСЕХ роботов счёта + GetOrders-сверка. Срок жизни стрима
// привязан к p.ctx — гасится Stop() (process-level), не к ctx вызывающего.
func (p *OrderStreamProvider) Start(accountID string, onLost func()) error {
	p.mu.Lock()
	if p.ctx.Err() != nil {
		p.mu.Unlock()
		return fmt.Errorf("order stream provider stopped")
	}
	if s, ok := p.streams[accountID]; ok && !s.stopped {
		s.mu.Lock()
		s.onLost = onLost
		s.mu.Unlock()
		p.mu.Unlock()
		return nil
	}
	p.mu.Unlock()

	sctx, scancel := context.WithCancel(p.ctx)
	s := &accountStream{
		provider:  p,
		accountID: accountID,
		ctx:       sctx,
		cancel:    scancel,
		cfg:       p.cfg,
		backoff:   p.cfg.InitialBackoff,
		after:     p.after,
		onLost:    onLost,
	}

	stream, evChan := p.client.NewOrderStream(sctx, accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	stream.Start()

	// Повторная проверка после создания: параллельный Start мог успеть создать стрим раньше.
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

	// Процессный хендлер заявок счёта подписывается ОДИН раз при установлении стрима: он account-wide,
	// маршрутизирует заявки всех роботов счёта по метке. subscribeToStream после p.mu.Unlock() (идёт s.mu).
	if handler != nil {
		p.subscribeToStream(s, handler)
		p.logger.Info("обработчик заявок счёта подписан (process-level)", zap.String("account", accountID))
	}
	p.logger.Info("order stream started", zap.String("account", accountID))
	return nil
}

// Subscribe подписывает subscriber на поток заявок счёта. Стрим обязан быть поднят через Start
// (иначе error). Идемпотентно для одного (subscriber, account): OrderStreamHandler — процесс-синглтон
// (один на счёт, маршрутизирует события по метке в сегменты всех роботов), поэтому повторная подписка
// ТОГО ЖЕ подписчика — no-op (nil), дублирующая доставка недоступна (дедупка по identity subscriber).
// Для процессного хендлера счёта предпочтителен SetOrderHandler (подписка при установлении стрима);
// Subscribe оставлен для остальных подписчиков/тестов. Разные подписчики на один счёт — каждый получает поток.
func (p *OrderStreamProvider) Subscribe(subscriber events.AccountOrderSubscriber, accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима заявок для счёта %s: сначала вызовите Start", accountID)
	}
	s.mu.Lock()
	stopped := s.stopped
	s.mu.Unlock()
	if stopped {
		return fmt.Errorf("стрим заявок %s остановлен", accountID)
	}
	p.subscribeToStream(s, subscriber)
	return nil
}

// subscribeToStream подписывает subscriber на конкретный активный стрим счёта (идемпотентно по identity
// subscriber). Предполагается, что стрим жив (не проверяет p.streams — только s.mu). Используется и
// Subscribe, и процессным хендлером (SetOrderHandler/ветка создания стрима в Start).
func (p *OrderStreamProvider) subscribeToStream(s *accountStream, subscriber events.AccountOrderSubscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	for _, sq := range s.subscribers {
		if sq.subscriber == subscriber {
			p.logger.Debug("подписчик уже подписан на заявки счёта (idempotent)",
				zap.String("account", s.accountID), zap.Int("subscribers", len(s.subscribers)))
			return
		}
	}
	sqctx, sqcancel := context.WithCancel(s.ctx)
	sq := &orderSubQueue{
		subscriber: subscriber,
		queue:      make(chan *events.OrderStateEvent, 100),
		ctx:        sqctx,
		cancel:     sqcancel,
	}
	s.subscribers = append(s.subscribers, sq)
	sq.wg.Add(1)
	go sq.processQueue()
	p.logger.Info("подписчик подписан на заявки счёта", zap.String("account", s.accountID), zap.Int("subscribers", len(s.subscribers)))
}

// Unsubscribe отписывает подписчика от потока заявок счёта. Очередь не закрывается: processQueue
// завершается по sq.ctx.Done(). При удалении последнего подписчика стрим живёт (общая жизнь процесса).
func (p *OrderStreamProvider) Unsubscribe(subscriber events.AccountOrderSubscriber, accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима заявок для счёта %s", accountID)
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
// Без аргументов — ВСЕ (полный выход процесса): глобальный признак p.cancel() + per-счёт Stop.
func (p *OrderStreamProvider) Stop(accounts ...string) error {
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

// stopAccount — остановка одного стрима счёта в строгом порядке.
func (p *OrderStreamProvider) stopAccount(accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return nil // идемпотентность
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

	s.wg.Wait() // runReader/processQueue завершились

	p.mu.Lock()
	delete(p.streams, accountID)
	p.mu.Unlock()
	return nil
}

// IsRunning — есть ли активный (не остановленный) поток заявок для accountID.
func (p *OrderStreamProvider) IsRunning(accountID string) bool {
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

// emitLost/emitReconnected/emitExhausted — рассылка метрик счёта (account-wide, не per-робот).
func (s *accountStream) emitLost()               { s.provider.metrics.StreamLost(s.accountID) }
func (s *accountStream) emitReconnected()        { s.provider.metrics.StreamReconnected(s.accountID) }
func (s *accountStream) emitExhausted()          { s.provider.metrics.StreamReconnectExhausted(s.accountID) }

// runReader — читает события заявок из канала per-счёт.
func (s *accountStream) runReader() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			s.provider.logger.Info("остановка чтения стрима заявок", zap.String("account", s.accountID))
			return
		case ev, ok := <-s.evChan:
			if !ok {
				// Канал закрыт — терминальный выход. Переподключаемся, если стрим ещё нужен.
				if !s.reconnect() {
					return
				}
				continue
			}
			// Событие пришло — соединение живо: сбрасываем счётчик попыток переподключения.
			s.mu.Lock()
			s.reconnectAttempts = 0
			s.mu.Unlock()
			s.dispatch(ev)
		}
	}
}

// reconnect — перезагрузка стрима per-счёт после разрыва (не более cfg.MaxAttempts). Возвращает false,
// когда переподключение больше не нужно: штатная остановка либо исчерпаны все попытки.
func (s *accountStream) reconnect() bool {
	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	s.emitLost()

	s.reconnectAttempts++
	if s.reconnectAttempts > s.cfg.MaxAttempts {
		s.provider.logger.Error("исчерпаны попытки переподключения, поток заявок потерян",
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
		// Реальная потеря потока → process-wide эскалация (AC-ERR-STREAM.1): ре-арм гейтов всех роботов.
		if onLost != nil {
			onLost()
		}
		return false
	}

	s.provider.logger.Warn("канал заявок закрыт, переподключение",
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
	defer s.mu.Unlock()
	if s.stopped || s.ctx.Err() != nil {
		return false
	}
	stream, evChan := s.provider.client.NewOrderStream(s.ctx, s.accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	s.backoff = s.cfg.InitialBackoff
	stream.Start()
	s.emitReconnected()
	s.provider.logger.Info("стрим заявок переподключён", zap.String("account", s.accountID))
	return true
}

// removeStream — отцепление стрима из карты при исчерпании reconnect со сверкой идентичности.
func (p *OrderStreamProvider) removeStream(accountID string, s *accountStream) {
	p.mu.Lock()
	if cur, ok := p.streams[accountID]; ok && cur == s {
		delete(p.streams, accountID)
	}
	p.mu.Unlock()
}

// dispatch — рассылка события ТОЛЬКО подписчикам своего стрима (не веером по всем счётам).
func (s *accountStream) dispatch(ev *events.OrderStateEvent) {
	s.mu.RLock()
	subscribers := make([]*orderSubQueue, len(s.subscribers))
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

// processQueue — обрабатывает очередь подписчика (горутина на подписчика; аналог subscriberQueue цен).
func (sq *orderSubQueue) processQueue() {
	defer sq.wg.Done()
	for {
		select {
		case <-sq.ctx.Done():
			return
		case ev, ok := <-sq.queue:
			if !ok {
				return
			}
			// Синхронный вызов с контекстом подписчика гарантирует порядок и прерываемость при остановке.
			sq.subscriber.SendOrderState(sq.ctx, ev)
		}
	}
}
