package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	// Официальные proto-типы от Финама
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/tools"
)

var (
	tickerFindRegexp = regexp.MustCompile(`^([^@]+)@`)
)

// Параметры переподключения ценового потока по умолчанию (находка №2: константы заменены
// типом ReconnectConfig, который настраивается через WithReconnect).
var defaultReconnectConfig = ReconnectConfig{
	InitialBackoff: time.Second,
	MaxBackoff:     30 * time.Second,
	MaxAttempts:    5,
}

//go:generate mockgen -destination=realtime_mock_test.go -package=provider -source=$GOFILE

// RealtimePriceSubscriber — подписчик на потоковые цены
type RealtimePriceSubscriber interface {
	SendPrice(ctx context.Context, price *store.PriceCandle)
}

// BarStreamer — интерфейс для стрима свечей
type BarStreamer interface {
	Start()
	Close()
}

// BarStreamCreator — интерфейс для создания стрима свечей
type BarStreamCreator interface {
	NewBarStreamWithChannel(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle)
}

// ReconnectConfig — параметры переподключения ценового потока (находка №2).
// Формально дублирует значения, которые раньше были пакетными константами
// (initialReconnectBackoff/maxReconnectBackoff/maxReconnectAttempts).
type ReconnectConfig struct {
	InitialBackoff time.Duration // стартовая пауза перед переподключением
	MaxBackoff     time.Duration // потолок экспоненциальной паузы
	MaxAttempts    int           // максимум попыток переподключения
}

// Option — функциональная опция конструктора NewRealtimePriceCandleProvider.
type Option func(*RealtimePriceCandleProvider)

// WithReconnect — задаёт ReconnectConfig, наследуемый в каждый symbolStream при Run (находка №2).
// Убирает хак прямой записи `provider.initialBackoff` в тестах.
func WithReconnect(cfg ReconnectConfig) Option {
	return func(p *RealtimePriceCandleProvider) { p.cfg = cfg }
}

// WithClock — инъектируемый таймер (форма time.After) для детерминированного
// таймингового reconnect-теста (никаких реальных time.Sleep). nil-значение по умолчанию = time.After.
// Прод-путь при этом НЕ теряет отменяемость: reconnect ждёт select {<-stream.ctx.Done(); <-after(d)}.
func WithClock(after func(time.Duration) <-chan time.Time) Option {
	return func(p *RealtimePriceCandleProvider) { p.after = after }
}

// WithLogger — задаёт процессный zap-логгер (единый журнал, треб. R6.29: провайдер переведён со
// stdlib log.Printf на процессный логгер). nil-значение по умолчанию = zap.NewNop().
func WithLogger(l *zap.Logger) Option {
	return func(p *RealtimePriceCandleProvider) { p.logger = l }
}

// PriceStreamMetrics — атрибутированные по роботу метрики ценового слоя (t-26, треб. C.9, AC-HAPPY.4).
// Реализация — monitoring.PriceStreamMetrics (проводка setter'ом). По умолчанию no-op (nopPriceStreamMetrics).
type PriceStreamMetrics interface {
	StreamLost(robotID, symbol string)
	StreamReconnected(robotID, symbol string)
	StreamReconnectExhausted(robotID, symbol string)
}

// nopPriceStreamMetrics — пустая реализация по умолчанию (тесты/отсутствие проводки).
type nopPriceStreamMetrics struct{}

func (nopPriceStreamMetrics) StreamLost(string, string)              {}
func (nopPriceStreamMetrics) StreamReconnected(string, string)       {}
func (nopPriceStreamMetrics) StreamReconnectExhausted(string, string) {}

// streamOwner — один владелец ценового потока символа (shared-stream t-24): его ctx (для Release
// по отмене), robotID (для атрибуции ценовых метрик, t-26) и onLost-колбэк эскалации потери потока
// именно этого робота.
type streamOwner struct {
	ctx     context.Context
	robotID string
	onLost  func()
}

// symbolStream — состояние одного ценового потока на символ ("TICKER@MIC").
type symbolStream struct {
	provider *RealtimePriceCandleProvider

	symbol    string
	ticker    string
	timeframe marketdata.TimeFrame

	ctx    context.Context // дочерний; отмена = Stop(symbol)/исчерпание → выход runReader/reconnect
	cancel context.CancelFunc

	stream  BarStreamer
	barChan <-chan *store.PriceCandle

	subscribers []*subscriberQueue // переехали сюда из провайдера
	mu          sync.RWMutex       // лок stream (список подписчиков/reconnect-поля)

	// reconnect per-символ
	cfg               ReconnectConfig // параметры backoff, унаследованы при Run (находка №2)
	backoff           time.Duration   // текущая пауза (стартует с cfg.InitialBackoff)
	reconnectAttempts int
	streamClosed      bool
	stopped           bool                                 // Stop(symbol)/исчерпание — стрим не «воскрешать» (reconnect не поднимает)
	after             func(time.Duration) <-chan time.Time // инъектируемый timer (clock); nil → time.After

	wg sync.WaitGroup // горутина runReader этого стрима (Stop(symbol) ждёт её)

	// владельцы потока символа (shared-stream t-24): N роботов на один (account,symbol).
	// Реальная потеря потока (reconnect исчерпан) рассылает onLost ВСЕМ владельцам;
	// teardown стрима — только на последнем владельце (Release).
	owners []streamOwner
}

// subscriberQueue — очередь/воркер одного подписчика на один стрим.
type subscriberQueue struct {
	subscriber RealtimePriceSubscriber
	queue      chan *store.PriceCandle
	ctx        context.Context // дочерний; отмена = Unsubscribe/Stop(symbol)
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// RealtimePriceCandleProvider — провайдер свечных данных в реальном времени.
// Обслуживает N символов: per-symbol контекст стрима вместо одиночных полей.
// Провайдерского wg НЕТ: все горутины учтены per-stream stream.wg.
type RealtimePriceCandleProvider struct {
	client BarStreamCreator
	ctx    context.Context
	cancel context.CancelFunc // глобальный стоп ВСЕХ символов (Stop())

	mu      sync.Mutex
	streams map[string]*symbolStream // key = полный symbol

	cfg     ReconnectConfig                      // default-конфиг, наследуется в каждый стрим при Run (находка №2)
	after   func(time.Duration) <-chan time.Time // инъектируемый clock (default: time.After)
	logger  *zap.Logger                          // процессный логгер (R6.29); читается стромами через s.provider.logger
	metrics PriceStreamMetrics                   // ценовые метрики (t-26, AC-HAPPY.4); nop по умолчанию
}

func NewRealtimePriceCandleProvider(client BarStreamCreator, opts ...Option) *RealtimePriceCandleProvider {
	ctx, cancel := context.WithCancel(context.Background())
	p := &RealtimePriceCandleProvider{
		client:  client,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(map[string]*symbolStream),
		cfg:     defaultReconnectConfig,
		logger:  zap.NewNop(),
		metrics: nopPriceStreamMetrics{},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// SetPriceStreamMetrics подключает атрибутированные ценовые метрики (t-26, AC-HAPPY.4).
// nil — no-op (остаётся nop). Идемпотентно; прод-проводка в DI после создания провайдера.
func (p *RealtimePriceCandleProvider) SetPriceStreamMetrics(m PriceStreamMetrics) {
	if m != nil {
		p.metrics = m
	}
}

// emitLost — потеря потока для всех владельцев символа (AC-HAPPY.4, C.10: рассылка как onLost).
func (p *RealtimePriceCandleProvider) emitLost(owners []streamOwner, symbol string) {
	for _, o := range owners {
		p.metrics.StreamLost(o.robotID, symbol)
	}
}

// emitReconnected — успешный реконнект для всех владельцев символа (C.9).
func (p *RealtimePriceCandleProvider) emitReconnected(owners []streamOwner, symbol string) {
	for _, o := range owners {
		p.metrics.StreamReconnected(o.robotID, symbol)
	}
}

// emitExhausted — исчерпание попыток реконнекта для всех владельцев символа (C.9, AC-HAPPY.4).
func (p *RealtimePriceCandleProvider) emitExhausted(owners []streamOwner, symbol string) {
	for _, o := range owners {
		p.metrics.StreamReconnectExhausted(o.robotID, symbol)
	}
}

// SetLogger задаёт процессный логгер поздней проводки (Bootstrap строит общий слой после создания
// провайдера). Идемпотентно; nil → no-op. Стримы читают логгер через s.provider.logger.
func (p *RealtimePriceCandleProvider) SetLogger(l *zap.Logger) {
	if l == nil {
		l = zap.NewNop()
	}
	p.logger = l
}

// Run поднимает ценовой стрим для symbol (decision Q1: timeframe задаётся здесь). Shared-stream (t-24):
// рассчитан на N роботов на один (account,symbol) — первый Run создаёт стрим, последующие присоединяются
// как владельцы (refcount), деля тот же symbolStream (AC-HAPPY.6). Срок жизни стрима отвязан от ctx первого
// владельца (context.WithCancel(p.ctx)) — отмена ctx одного робота не убивает поток соседей.
// onLost — per-владелец колбэк потери потока (эскалация своего робота; реальная потеря рассылается всем).
func (p *RealtimePriceCandleProvider) Run(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, robotID string, onLost func()) error {
	if !strings.Contains(symbol, "@") {
		return fmt.Errorf("неверный формат символа: ожидается symbol@MIC, получено %s", symbol)
	}
	ticker := tools.GetTickerFromSymbol(symbol)
	if ticker == "" {
		return fmt.Errorf("cant get ticker from symbol %s", symbol)
	}

	p.mu.Lock()
	// Провайдер глобально остановлен (Stop()) — признак через p.ctx (AC-ERR.1).
	if p.ctx.Err() != nil {
		p.mu.Unlock()
		return fmt.Errorf("провайдер остановлен")
	}

	// Shared-stream: если стрим символа жив, присоединяемся как владелец (не новая горутина/канал).
	if s, ok := p.streams[symbol]; ok && !s.stopped {
		if s.attachOwner(ctx, robotID, onLost) {
			p.mu.Unlock()
			p.spawnOwnerObserver(s, symbol, ctx)
			return nil
		}
	}
	p.mu.Unlock()

	// Первый владелец: создаём новый symbolStream. Собственный ctx от p.ctx (НЕ от ctx владельца),
	// чтобы отмена первого владельца не гасила стрим последующих (shared-stream).
	sctx, scancel := context.WithCancel(p.ctx)
	s := &symbolStream{
		provider:  p,
		symbol:    symbol,
		ticker:    ticker,
		timeframe: timeframe,
		ctx:       sctx,
		cancel:    scancel,
		cfg:       p.cfg, // наследование копии (находка №2)
		backoff:   p.cfg.InitialBackoff,
		after:     p.after, // наследование clock (находка №2)
		owners:    []streamOwner{{ctx: ctx, robotID: robotID, onLost: onLost}},
	}

	stream, barChan := p.client.NewBarStreamWithChannel(sctx, symbol, timeframe)
	s.stream = stream
	s.barChan = barChan
	s.streamClosed = false

	stream.Start()

	p.mu.Lock()
	// Повторная проверка: между первым Unlock и этим Lock другой goroutine мог создать стрим —
	// тогда присоединяемся к существующему вместо создания второго (гонка двух первых владельцев).
	if cur, ok := p.streams[symbol]; ok && !cur.stopped {
		p.mu.Unlock()
		if cur.attachOwner(ctx, robotID, onLost) {
			p.spawnOwnerObserver(cur, symbol, ctx)
			return nil
		}
		return p.Run(ctx, symbol, timeframe, robotID, onLost)
	}
	p.streams[symbol] = s
	s.wg.Add(1)
	go s.runReader()
	p.mu.Unlock()

	p.spawnOwnerObserver(s, symbol, ctx)
	p.logger.Info("ценовой стрим запущен", zap.String("symbol", symbol), zap.Int("owners", 1))
	return nil
}

// attachOwner присоединяет владельца к существующему стриму символа (shared-stream). Идемпотентно для
// одного и того же ctx (тот же робот поверх уже принадлежащего ему стрима). nil — стрим уже остановлен.
func (s *symbolStream) attachOwner(ctx context.Context, robotID string, onLost func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return false
	}
	for i := range s.owners {
		if s.owners[i].ctx == ctx {
			// Тот же владелец уже присоединён (повторный Run без Release) — обновляем robotID/onLost, не дублируем.
			s.owners[i].robotID = robotID
			s.owners[i].onLost = onLost
			return true
		}
	}
	s.owners = append(s.owners, streamOwner{ctx: ctx, robotID: robotID, onLost: onLost})
	return true
}

// Release снимает владение ОДНОГО робота символа (shared-stream t-24; runner использует на сбое подписки,
// чтобы не гасить общий стрим соседей). Реальный teardown — на последнем владельце. Отмена ctx робота
// через наблюдателя (spawnOwnerObserver) эквивалентна Release.
func (p *RealtimePriceCandleProvider) Release(ctx context.Context, symbol string) error {
	p.mu.Lock()
	s, ok := p.streams[symbol]
	p.mu.Unlock()
	if !ok {
		return nil // идемпотентно: стрима уже нет
	}
	return p.dropOwner(s, symbol, ctx)
}

// dropOwner удаляет владельца из стрима; на последнем — identity-safe teardown именно ЭТОГО инстанса.
func (p *RealtimePriceCandleProvider) dropOwner(s *symbolStream, symbol string, ctx context.Context) error {
	s.mu.Lock()
	idx := -1
	for i, o := range s.owners {
		if o.ctx == ctx {
			idx = i
			break
		}
	}
	if idx >= 0 {
		s.owners = append(s.owners[:idx], s.owners[idx+1:]...)
	}
	last := len(s.owners) == 0
	s.mu.Unlock()
	if !last {
		return nil // есть другие владельцы — стрим живёт для соседей
	}

	// Последний владелец уходит: teardown СТРОГО ЭТОГО инстанса. Если по symbol уже лежит НОВЫЙ стрим
	// (рестарт/пересоздание) или стрима нет — старый владелец не трогает новый поток (identity-safe).
	p.mu.Lock()
	cur, ok := p.streams[symbol]
	p.mu.Unlock()
	if !ok || cur != s {
		return nil
	}
	return p.Stop(symbol)
}

// spawnOwnerObserver — по отмене ctx владельца отпускает ТОЛЬКО его владение (shared-stream):
// не глобальный Stop символа, а Release — стрим живёт, пока есть другие владельцы (AC-HAPPY.5/6).
func (p *RealtimePriceCandleProvider) spawnOwnerObserver(s *symbolStream, symbol string, ctx context.Context) {
	go func() {
		<-ctx.Done()
		_ = p.Release(ctx, symbol)
	}()
}

// Subscribe подписывает subscriber на конкретный символ. Стрим обязан быть поднят через Run
// (иначе error, AC-EDGE.1). Повторная подписка того же (subscriber, symbol) — error (AC-EDGE.3).
func (p *RealtimePriceCandleProvider) Subscribe(subscriber RealtimePriceSubscriber, symbol string) error {
	p.mu.Lock()
	s, ok := p.streams[symbol]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима для %s: сначала вызовите Run", symbol)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stopped {
		return fmt.Errorf("стрим %s остановлен", symbol)
	}
	for _, sq := range s.subscribers {
		if sq.subscriber == subscriber {
			return fmt.Errorf("подписчик уже подписан на %s", symbol)
		}
	}

	sqctx, sqcancel := context.WithCancel(s.ctx)
	sq := &subscriberQueue{
		subscriber: subscriber,
		queue:      make(chan *store.PriceCandle, 100), // буфер 100 событий
		ctx:        sqctx,
		cancel:     sqcancel,
	}
	s.subscribers = append(s.subscribers, sq)
	sq.wg.Add(1)
	go sq.processQueue()

	p.logger.Info("подписчик подписан на цены", zap.String("symbol", symbol), zap.Int("subscribers", len(s.subscribers)))
	return nil
}

// Unsubscribe отписывает подписчика от символа. Очередь НЕ закрывается: processQueue завершается
// по sq.ctx.Done(). При удалении последнего подписчика стрим живёт (владелец — Run, AC-EDGE.9).
func (p *RealtimePriceCandleProvider) Unsubscribe(subscriber RealtimePriceSubscriber, symbol string) error {
	p.mu.Lock()
	s, ok := p.streams[symbol]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("нет активного стрима для %s", symbol)
	}

	s.mu.Lock()
	for i, sq := range s.subscribers {
		if sq.subscriber == subscriber {
			sq.cancel()
			s.subscribers = append(s.subscribers[:i], s.subscribers[i+1:]...)
			s.mu.Unlock()
			// Ждём завершения processQueue ПОСЛЕ снятия лока (по sq.ctx.Done()).
			sq.wg.Wait()
			return nil
		}
	}
	s.mu.Unlock()
	return fmt.Errorf("подписчик не найден на %s", symbol)
}

// Stop останавливает один или все символы (variadic; Go не допускает перегрузку
// Stop(symbol) и Stop() одновременно — Stop(symbols ...string) покрывает оба вызова).
// С одним аргументом — строгий порядок per-symbol (треб. 7/20):
// stream.cancel() → закрыть стрим → sq.cancel() подписчиков (ДО stream.wg.Wait()) → дождаться
// stream.wg → удалить из streams. Идемпотентно (AC-EDGE.6/7).
// Без аргументов — ВСЕ символы (полный выход процесса): глобальный признак p.cancel()
// (для Run после Stop(), AC-ERR.1), затем per-symbol Stop для каждого.
func (p *RealtimePriceCandleProvider) Stop(symbols ...string) error {
	if len(symbols) == 0 {
		// Полный выход: отменяем глобальный контекст (признак остановки для Run).
		p.cancel()

		p.mu.Lock()
		all := make([]string, 0, len(p.streams))
		for symbol := range p.streams {
			all = append(all, symbol)
		}
		p.mu.Unlock()

		// Останавливаем каждый стрим без удержания p.mu (изоляция, AC-HAPPY.4/5).
		for _, symbol := range all {
			_ = p.Stop(symbol)
		}
		return nil
	}

	for _, symbol := range symbols {
		err := p.stopSymbol(symbol)
		if err != nil {
			return err
		}
	}
	return nil
}

// stopSymbol — остановка одного символа в строгом порядке (треб. 7/20).
func (p *RealtimePriceCandleProvider) stopSymbol(symbol string) error {
	p.mu.Lock()
	s, ok := p.streams[symbol]
	p.mu.Unlock()
	if !ok {
		return nil // идемпотентность
	}

	// Сигнал для runReader/reconnect выйти (backoff — отменяемый, важная №1 ревью).
	s.cancel()

	s.mu.Lock()
	if !s.streamClosed && s.stream != nil {
		s.stream.Close()
		s.streamClosed = true
	}
	s.stopped = true
	for _, sq := range s.subscribers {
		sq.cancel() // разблокирует dispatchBar/processQueue, НЕ закрывает очередь
	}
	s.mu.Unlock()

	s.wg.Wait() // runReader/processQueue завершились

	p.mu.Lock()
	delete(p.streams, symbol)
	p.mu.Unlock()
	return nil
}

// IsRunning — есть ли активный (не остановленный) стрим для symbol (decision Q3).
// s.stopped пишется под s.mu (reconnect/stopSymbol), поэтому читаем его под s.mu,
// а не только под p.mu (иначе data race, обнаруженный -race).
func (p *RealtimePriceCandleProvider) IsRunning(symbol string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.streams[symbol]
	if !ok {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.stopped
}

// removeStream — отцепление стрима из карты (при исчерпании reconnect) со сверкой идентичности.
func (p *RealtimePriceCandleProvider) removeStream(symbol string, s *symbolStream) {
	p.mu.Lock()
	if cur, ok := p.streams[symbol]; ok && cur == s {
		delete(p.streams, symbol)
	}
	p.mu.Unlock()
}

// runReader — читает свечи из канала per-stream.
func (s *symbolStream) runReader() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			s.provider.logger.Info("остановка чтения ценового стрима", zap.String("symbol", s.symbol))
			return
		case bar, ok := <-s.barChan:
			if !ok {
				// Канал закрыт — разрыв соединения. Переподключаемся, если стрим ещё нужен.
				if !s.reconnect() {
					return
				}
				continue
			}
			// Пришёл бар — соединение живое: сбрасываем счётчик попыток переподключения.
			s.mu.Lock()
			s.reconnectAttempts = 0
			s.mu.Unlock()
			s.dispatchBar(bar)
		}
	}
}

// reconnect — перезагрузка стрима per-symbol после разрыва (не более cfg.MaxAttempts попыток
// с нарастающим backoff). Возвращает false, когда переподключение больше не нужно:
// штатная остановка (Stop/отмена context) либо исчерпаны все попытки.
func (s *symbolStream) reconnect() bool {
	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}

	// t-26 (AC-HAPPY.4): разрыв соединения → loss для всех владельцев символа (робот-атрибуция).
	ownersAll := append([]streamOwner(nil), s.owners...)
	s.provider.emitLost(ownersAll, s.symbol)

	// Очередная попытка; после исчерпания лимита сдаёмся.
	s.reconnectAttempts++
	if s.reconnectAttempts > s.cfg.MaxAttempts {
		s.provider.logger.Error("исчерпаны попытки переподключения, поток цен потерян",
			zap.String("symbol", s.symbol), zap.Int("max_attempts", s.cfg.MaxAttempts))

		// Исчерпание именно этого символа: помечаем stopped, отменяем контекст стрима (треб.14,
		// AC-ERR.4 — детерминированно освобождает ресурсы, привязанные к s.ctx, в т.ч. gRPC-слоя),
		// затем своих подписчиков (их processQueue завершаются — без утечки горутин, AC-ERR.4),
		// отцепляем из streams.
		s.stopped = true
		s.streamClosed = true
		s.cancel()
		subs := s.subscribers
		s.subscribers = nil
		owners := s.owners
		s.owners = nil
		s.mu.Unlock()

		for _, sq := range subs {
			sq.cancel()
			sq.wg.Wait()
		}
		s.provider.removeStream(s.symbol, s)

		// t-26 (AC-HAPPY.4): исчерпание попыток → exhaust для всех владельцев символа.
		s.provider.emitExhausted(owners, s.symbol)

		// Shared-stream: реальная потеря потока → эскалация ВСЕМ владельцам символа (каждый робот
		// останавливает себя; AC-HAPPY.6/EDGE.5). Не глобальный cancel процесса.
		for _, o := range owners {
			if o.onLost != nil {
				o.onLost()
			}
		}
		return false
	}

	s.provider.logger.Warn("канал цен закрыт, переподключение",
		zap.String("symbol", s.symbol), zap.Int("attempt", s.reconnectAttempts), zap.Int("max_attempts", s.cfg.MaxAttempts))

	// Мёртвый стрим помечаем закрытым: разрыв произошёл, потому что финам сам вызвал Close() —
	// повторный Close() дал бы panic, поэтому Stop(symbol) не должен его трогать.
	s.streamClosed = true

	// Нарастающий backoff между попытками (ожидание — ВНЕ лока).
	delay := s.backoff
	s.backoff = min(s.backoff*2, s.cfg.MaxBackoff)
	after := s.after
	if after == nil {
		after = time.After
	}
	s.mu.Unlock()

	// Отменяемое ожидание: Stop(symbol)/исчерпание во время backoff прерывается немедленно
	// (важная №1 ревью: поток не блокирует stream.wg.Wait() до MaxBackoff).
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

	stream, barChan := s.provider.client.NewBarStreamWithChannel(s.ctx, s.symbol, s.timeframe)
	s.stream = stream
	s.barChan = barChan
	s.streamClosed = false
	s.backoff = s.cfg.InitialBackoff
	stream.Start()
	// t-26 (AC-HAPPY.4): успешный реконнект для всех владельцев символа.
	s.provider.emitReconnected(ownersAll, s.symbol)
	s.provider.logger.Info("ценовой стрим переподключён", zap.String("symbol", s.symbol))
	return true
}

// dispatchBar — рассылка свечи ТОЛЬКО подписчикам своего stream (не веером по всем символам).
// Защита роутинга: свеча с чужим Ticker пропускается (AC-HAPPY.2/10).
func (s *symbolStream) dispatchBar(candle *store.PriceCandle) {
	if candle == nil || candle.Ticker != s.ticker {
		return
	}

	s.mu.RLock()
	subscribers := make([]*subscriberQueue, len(s.subscribers))
	copy(subscribers, s.subscribers)
	s.mu.RUnlock()

	if len(subscribers) == 0 {
		return
	}

	for _, sq := range subscribers {
		select {
		case sq.queue <- candle:
			// Отправлено в очередь
		case <-sq.ctx.Done():
			// Подписчик отписан/остановлен — пропускаем
		}
	}
}

// processQueue — обрабатывает очередь подписчика (запускается в отдельной горутине).
// Очередь НЕ закрывается: выход по sq.ctx.Done() (Unsubscribe/Stop/исчерпание).
func (sq *subscriberQueue) processQueue() {
	defer sq.wg.Done()
	for {
		select {
		case <-sq.ctx.Done():
			return
		case price, ok := <-sq.queue:
			if !ok {
				// Очередь не закрывается; защита на случай внешнего close (не должно происходить).
				return
			}
			// Синхронный вызов SendPrice с контекстом подписчика гарантирует порядок
			// и позволяет прервать блокирующую отправку в движок при остановке (треб. 21).
			sq.subscriber.SendPrice(sq.ctx, price)
		}
	}
}
