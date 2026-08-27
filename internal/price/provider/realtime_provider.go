package provider

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	// Официальные proto-типы от Финама
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

var (
	tickerFindRegexp = regexp.MustCompile(`^([^@]+)@`)
)

// BarEvent — событие новой свечи
type BarEvent struct {
	Ticker string
	Candle *store.PriceCandle
	Error  error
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

// subscriberQueue — внутренняя структура для управления очередью подписчика
type subscriberQueue struct {
	subscriber RealtimePriceSubscriber
	queue      chan *store.PriceCandle
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// RealtimePriceCandleProvider — провайдер свечных данных в реальном времени
type RealtimePriceCandleProvider struct {
	client BarStreamCreator
	ctx    context.Context
	cancel context.CancelFunc

	ticker    string
	symbol    string
	timeframe marketdata.TimeFrame

	subscribers []*subscriberQueue
	mu          sync.RWMutex

	stream  BarStreamer
	barChan <-chan *store.PriceCandle

	running bool
	stopped bool // Stop уже вызывался (идемпотентность, защита от двойного close очередей)
	wg      sync.WaitGroup
}

func NewRealtimePriceCandleProvider(client BarStreamCreator) *RealtimePriceCandleProvider {
	ctx, cancel := context.WithCancel(context.Background())
	return &RealtimePriceCandleProvider{
		client:      client,
		ctx:         ctx,
		cancel:      cancel,
		subscribers: make([]*subscriberQueue, 0),
	}
}

// Run запускает провайдера
func (p *RealtimePriceCandleProvider) Run(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return fmt.Errorf("провайдер уже запущен для %s", p.symbol)
	}

	if !strings.Contains(symbol, "@") {
		return fmt.Errorf("неверный формат символа: ожидается symbol@MIC, получено %s", symbol)
	}

	ticker := getTickerFromSymbol(symbol)
	if ticker == "" {
		return fmt.Errorf("cant get ticker from symbol %s", symbol)
	}

	p.ticker = ticker
	p.symbol = symbol
	p.timeframe = timeframe

	stream, barChan := p.client.NewBarStreamWithChannel(ctx, symbol, timeframe)
	p.stream = stream
	p.barChan = barChan

	p.stream.Start()

	p.running = true
	p.wg.Add(1)
	go p.runReader()

	// Единый механизм остановки через контекст (см. 3.2): по отмене внешнего ctx
	// (тот же, что сигналит движку) провайдер штатно останавливается — наблюдатель
	// вызывает Stop(), который закрывает стрим/очереди и ждёт горутины. Явный вызов
	// Stop() извне больше не требуется.
	go func() {
		<-ctx.Done()
		_ = p.Stop()
	}()

	log.Printf("[PriceProvider] ✅ Запущен стрим для %s", symbol)
	return nil
}

// runReader — читает свечи из канала
func (p *RealtimePriceCandleProvider) runReader() {
	defer p.wg.Done()
	defer func() {
		p.mu.Lock()
		p.running = false
		p.mu.Unlock()
	}()

	for {
		select {
		case <-p.ctx.Done():
			log.Printf("[PriceProvider] ⏹️ Остановка чтения для %s", p.symbol)
			return
		case bar, ok := <-p.barChan:
			if !ok {
				log.Printf("[PriceProvider] ⚠️ Канал закрыт для %s", p.symbol)
				return
			}
			p.dispatchBar(bar)
		}
	}
}

// dispatchBar — рассылка свечи всем подписчикам через их очереди
func (p *RealtimePriceCandleProvider) dispatchBar(candle *store.PriceCandle) {
	// Проверяем, работает ли провайдер
	p.mu.RLock()
	if !p.running {
		p.mu.RUnlock()
		log.Printf("[PriceProvider] ⚠️ Провайдер остановлен, пропускаем бар для %s", p.symbol)
		return
	}
	subscribers := make([]*subscriberQueue, len(p.subscribers))
	copy(subscribers, p.subscribers)
	p.mu.RUnlock()

	if len(subscribers) == 0 {
		return
	}

	// Отправляем событие в очередь каждого подписчика
	for _, sq := range subscribers {
		select {
		case sq.queue <- candle:
			// Отправлено в очередь
		case <-p.ctx.Done():
			// Провайдер остановлен — выходим
			return
			//default:
			// Очередь переполнена — логируем и пропускаем
			//	log.Printf("[PriceProvider] ⚠️ Очередь подписчика переполнена, пропускаем бар для %s", p.symbol)
		}
	}
}

// processQueue — обрабатывает очередь подписчика (запускается в отдельной горутине)
func (p *RealtimePriceCandleProvider) processQueue(sq *subscriberQueue) {
	defer sq.wg.Done()
	// НЕ ЗАКРЫВАЕМ КАНАЛ ЗДЕСЬ — это делает Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case price, ok := <-sq.queue:
			if !ok {
				// Канал закрыт извне — выходим
				return
			}
			// Синхронный вызов SendPrice гарантирует порядок
			sq.subscriber.SendPrice(p.ctx, price)
		}
	}
}

// Subscribe — подписка подписчика
func (p *RealtimePriceCandleProvider) Subscribe(subscriber RealtimePriceSubscriber) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return fmt.Errorf("провайдер не запущен, сначала вызовите Run()")
	}

	// Создаем очередь для подписчика
	sq := &subscriberQueue{
		subscriber: subscriber,
		queue:      make(chan *store.PriceCandle, 100), // Буфер 100 событий
	}

	// Запускаем горутину для обработки очереди
	sq.wg.Add(1)
	go p.processQueue(sq)

	p.subscribers = append(p.subscribers, sq)
	log.Printf("[PriceProvider] 📋 Подписан подписчик для %s (всего: %d)", p.symbol, len(p.subscribers))
	return nil
}

// Unsubscribe — отписка подписчика
func (p *RealtimePriceCandleProvider) Unsubscribe(subscriber RealtimePriceSubscriber) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, sq := range p.subscribers {
		if sq.subscriber == subscriber {
			// Закрываем очередь (если еще не закрыта)
			select {
			case <-sq.queue:
				// Канал уже закрыт
			default:
				close(sq.queue)
			}
			// Ждем завершения горутины
			sq.wg.Wait()
			// Удаляем из списка
			p.subscribers = append(p.subscribers[:i], p.subscribers[i+1:]...)
			log.Printf("[PriceProvider] 📤 Отписан подписчик для %s (осталось: %d)", p.symbol, len(p.subscribers))
			return nil
		}
	}
	return fmt.Errorf("подписчик не найден")
}

// Stop — остановка провайдера
func (p *RealtimePriceCandleProvider) Stop() error {
	// Идемпотентность: повторный Stop (например, наблюдатель по ctx + явный вызов)
	// не должен закрывать очереди дважды — это привело бы к panic на close канала.
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return nil
	}
	p.stopped = true
	p.mu.Unlock()

	// Отменяем контекст — это сигнал для всех горутин остановиться
	p.cancel()

	// Закрываем стрим
	if p.stream != nil {
		p.stream.Close()
	}

	// Закрываем очереди всех подписчиков
	p.mu.Lock()
	for _, sq := range p.subscribers {
		close(sq.queue)
	}
	p.mu.Unlock()

	// Ждем завершения горутины чтения
	p.wg.Wait()

	// Ждем завершения всех горутин обработки очередей
	p.mu.Lock()
	for _, sq := range p.subscribers {
		sq.wg.Wait()
	}
	p.mu.Unlock()

	// Обновляем состояние
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return nil
	}

	log.Printf("[PriceProvider] ⏹️ Остановка провайдера для %s", p.symbol)
	p.running = false

	log.Printf("[PriceProvider] ✅ Провайдер для %s остановлен", p.symbol)
	return nil
}

// IsRunning — проверка состояния
func (p *RealtimePriceCandleProvider) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

func getTickerFromSymbol(symbol string) string {
	// Регулярное выражение: захватывает все символы до первого символа @
	matches := tickerFindRegexp.FindStringSubmatch(symbol)

	if len(matches) > 1 {
		ticker := matches[1]
		return ticker
	}

	return ""
}
