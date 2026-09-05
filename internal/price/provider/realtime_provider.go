package provider

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	// Официальные proto-типы от Финама
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"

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
	cfg               ReconnectConfig           // параметры backoff, унаследованы при Run (находка №2)
	backoff           time.Duration             // текущая пауза (стартует с cfg.InitialBackoff)
	reconnectAttempts int
	streamClosed      bool
	stopped           bool // Stop(symbol)/исчерпание — стрим не «воскрешать» (reconnect не поднимает)
	after             func(time.Duration) <-chan time.Time // инъектируемый timer (clock); nil → time.After

	wg sync.WaitGroup // горутина runReader этого стрима (Stop(symbol) ждёт её)

	// потеря именно ЭТОГО символа → эскалация только своего робота
	onReconnectExhausted func()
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

	cfg   ReconnectConfig                        // default-конфиг, наследуется в каждый стрим при Run (находка №2)
	after func(time.Duration) <-chan time.Time   // инъектируемый clock (default: time.After)
}

func NewRealtimePriceCandleProvider(client BarStreamCreator, opts ...Option) *RealtimePriceCandleProvider {
	ctx, cancel := context.WithCancel(context.Background())
	p := &RealtimePriceCandleProvider{
		client:  client,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(map[string]*symbolStream),
		cfg:     defaultReconnectConfig,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Run поднимает ценовой стрим для symbol (decision Q1: timeframe задаётся здесь).
// onLost — per-symbol колбэк потери потока (decision B по находке №1; отдельного сеттера нет),
// вызывается при исчерпании попыток reconnect именно этого символа.
func (p *RealtimePriceCandleProvider) Run(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, onLost func()) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Провайдер глобально остановлен (Stop()) — признак через p.ctx (AC-ERR.1).
	if p.ctx.Err() != nil {
		return fmt.Errorf("провайдер остановлен")
	}

	if !strings.Contains(symbol, "@") {
		return fmt.Errorf("неверный формат символа: ожидается symbol@MIC, получено %s", symbol)
	}
	ticker := tools.GetTickerFromSymbol(symbol)
	if ticker == "" {
		return fmt.Errorf("cant get ticker from symbol %s", symbol)
	}

	// На один символ — ровно один Run/один symbolStream (AC-EDGE.2, треб. 5).
	if _, ok := p.streams[symbol]; ok {
		return fmt.Errorf("провайдер уже запущен для %s", symbol)
	}

	sctx, scancel := context.WithCancel(ctx)
	s := &symbolStream{
		provider:             p,
		symbol:               symbol,
		ticker:               ticker,
		timeframe:            timeframe,
		ctx:                  sctx,
		cancel:               scancel,
		cfg:                  p.cfg,   // наследование копии (находка №2)
		backoff:              p.cfg.InitialBackoff,
		after:                p.after, // наследование clock (находка №2)
		onReconnectExhausted: onLost,
	}

	stream, barChan := p.client.NewBarStreamWithChannel(sctx, symbol, timeframe)
	s.stream = stream
	s.barChan = barChan
	s.streamClosed = false

	stream.Start()

	p.streams[symbol] = s
	s.wg.Add(1)
	go s.runReader()

	// Горутина-наблюдатель: по отмене внешнего ctx останавливаем ТОЛЬКО этот символ
	// (AC-EDGE.10/13) — робот одного символа не гасит остальных в общем провайдере.
	go func() {
		<-ctx.Done()
		_ = p.Stop(symbol)
	}()

	log.Printf("[PriceProvider] ✅ Запущен стрим для %s", symbol)
	return nil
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

	log.Printf("[PriceProvider] 📋 Подписан подписчик на %s (всего: %d)", symbol, len(s.subscribers))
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
			log.Printf("[PriceProvider] ⏹️ Остановка чтения для %s", s.symbol)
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

	// Очередная попытка; после исчерпания лимита сдаёмся.
	s.reconnectAttempts++
	if s.reconnectAttempts > s.cfg.MaxAttempts {
		onLost := s.onReconnectExhausted
		log.Printf("[PriceProvider] ❌ Исчерпаны попытки переподключения для %s (%d), поток цен потерян", s.symbol, s.cfg.MaxAttempts)

		// Исчерпание именно этого символа: помечаем stopped, отменяем контекст стрима (треб.14,
		// AC-ERR.4 — детерминированно освобождает ресурсы, привязанные к s.ctx, в т.ч. gRPC-слоя),
		// затем своих подписчиков (их processQueue завершаются — без утечки горутин, AC-ERR.4),
		// отцепляем из streams.
		s.stopped = true
		s.streamClosed = true
		s.cancel()
		subs := s.subscribers
		s.subscribers = nil
		s.mu.Unlock()

		for _, sq := range subs {
			sq.cancel()
			sq.wg.Wait()
		}
		s.provider.removeStream(s.symbol, s)

		// Эскалация робота-владельца символа (не глобальный cancel).
		if onLost != nil {
			onLost()
		}
		return false
	}

	log.Printf("[PriceProvider] ⚠️ Канал закрыт для %s из-за разрыва коннекта, переподключение (%d/%d)...",
		s.symbol, s.reconnectAttempts, s.cfg.MaxAttempts)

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
	log.Printf("[PriceProvider] ✅ Стрим для %s переподключён", s.symbol)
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
