package provider

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	// Официальные proto-типы от Финама
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/golang/mock/gomock"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// ============================================================
// 4. ТЕСТЫ
// ============================================================

// immediateAfter — инъектируемый таймер для детерминированного reconnect-теста (находка №2):
// возвращает уже закрытый канал, так что ожидание backoff мгновенно и без реального time.Sleep.
func immediateAfter(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// newMockRealtimeClient создает gomock-моки для BarStreamCreator/BarStream
// и возвращает мок-клиент вместе с каналом баров, который использует провайдер.
func newMockRealtimeClient(ctrl *gomock.Controller) (*MockBarStreamCreator, chan *store.PriceCandle) {
	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()

	barChan := make(chan *store.PriceCandle, 10)
	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(barStream, barChan).
		AnyTimes()

	return creator, barChan
}

// TestNewRealtimePriceCandleProvider — проверка создания провайдера
func TestNewRealtimePriceCandleProvider(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	if provider == nil {
		t.Fatal("провайдер не должен быть nil")
	}

	if provider.streams == nil {
		t.Error("карта стримов не должна быть nil")
	}
}

// TestProviderRun — проверка запуска провайдера на символ
func TestProviderRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// 1. Успешный запуск
	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}

	if !provider.IsRunning(symbol) {
		t.Error("символ должен быть запущен")
	}

	// 2. Попытка запуска с неверным форматом символа
	err = provider.Run(ctx, "INVALID", timeframe, "test-robot", nil)
	if err == nil {
		t.Error("ожидалась ошибка для неверного формата символа")
	}

	// 3. Повторный Run на ТОТ ЖЕ символ — shared-join (AC-HAPPY.6): второй владелец присоединяется
	// к существующему стриму, а НЕ ошибка (замена C4-запрета на shared-stream).
	ctx2 := context.Background()
	if err = provider.Run(ctx2, symbol, timeframe, "test-robot", nil); err != nil {
		t.Fatalf("ожидался успешный shared-join при повторном Run на тот же символ, got %v", err)
	}
	if !provider.IsRunning(symbol) {
		t.Error("символ должен оставаться запущенным после shared-join")
	}

	// 4. Остановка одного символа
	err = provider.Stop(symbol)
	if err != nil {
		t.Fatalf("ошибка остановки провайдера: %v", err)
	}

	if provider.IsRunning(symbol) {
		t.Error("символ должен быть остановлен")
	}
}

// TestProviderSubscribe — проверка подписки/отписки на символ
func TestProviderSubscribe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// Запускаем провайдер
	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// 1. Подписка
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber, symbol)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// Проверяем, что подписчик добавился в стрим
	stream := provider.streams[symbol]
	stream.mu.RLock()
	subCount := len(stream.subscribers)
	stream.mu.RUnlock()

	if subCount != 1 {
		t.Errorf("ожидался 1 подписчик, получено %d", subCount)
	}

	// 2. Подписка без запущенного стрима (AC-EDGE.1)
	provider2 := NewRealtimePriceCandleProvider(client)
	err = provider2.Subscribe(subscriber, symbol)
	if err == nil {
		t.Error("ожидалась ошибка подписки без активного стрима")
	}

	// 3. Отписка
	err = provider.Unsubscribe(subscriber, symbol)
	if err != nil {
		t.Fatalf("ошибка отписки: %v", err)
	}

	stream = provider.streams[symbol]
	stream.mu.RLock()
	subCount = len(stream.subscribers)
	stream.mu.RUnlock()

	if subCount != 0 {
		t.Errorf("ожидалось 0 подписчиков, получено %d", subCount)
	}

	// 4. Отписка несуществующего подписчика
	err = provider.Unsubscribe(NewTestSubscriber(), symbol)
	if err == nil {
		t.Error("ожидалась ошибка при отписке несуществующего подписчика")
	}
}

// TestProviderUnsubscribe_StopsOnlyThatSubscriber — отписка одного подписчика НЕ гасит общий стрим
// символа (shared-stream, два владельца) и прекращает доставку ТОЛЬКО ему: после Unsubscribe(A) свечи
// продолжают идти в B, но не в A. Регрессия на утечку подписки движка остановленного робота
// (Runner.terminate → Provider.Unsubscribe снимает очередь движка со стрима для соседей).
func TestProviderUnsubscribe_StopsOnlyThatSubscriber(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// Два владельца (shared-stream): A и B делят один стрим символа.
	ctxA, cancelA := context.WithCancel(ctx)
	defer cancelA()
	ctxB, cancelB := context.WithCancel(ctx)
	defer cancelB()

	if err := provider.Run(ctxA, symbol, timeframe, "robot-A", nil); err != nil {
		t.Fatalf("ошибка запуска провайдера (A): %v", err)
	}
	if err := provider.Run(ctxB, symbol, timeframe, "robot-B", nil); err != nil {
		t.Fatalf("ошибка запуска провайдера (B): %v", err)
	}
	defer provider.Stop()

	subA := NewTestSubscriber()
	subB := NewTestSubscriber()
	if err := provider.Subscribe(subA, symbol); err != nil {
		t.Fatalf("ошибка подписки (A): %v", err)
	}
	if err := provider.Subscribe(subB, symbol); err != nil {
		t.Fatalf("ошибка подписки (B): %v", err)
	}

	stream := provider.streams[symbol]

	// 1. Первая свеча — оба получают.
	stream.dispatchBar(createTestCandle(symbol, 100.0, 101.5, 99.5, 101.0, 1000))
	if !subA.WaitForBars(1, 2*time.Second) || !subB.WaitForBars(1, 2*time.Second) {
		t.Fatalf("первая свеча не дошла до обоих подписчиков: A=%d B=%d",
			len(subA.GetBars()), len(subB.GetBars()))
	}

	// 2. Отписываем A — очередь A останавливается, стрим символа остаётся жив (владелец B).
	if err := provider.Unsubscribe(subA, symbol); err != nil {
		t.Fatalf("ошибка отписки (A): %v", err)
	}
	if _, ok := provider.streams[symbol]; !ok {
		t.Fatal("стрим символа не должен гаснуть при отписке одного подписчика (shared-stream)")
	}

	// 3. Вторая свеча — идёт в B, но НЕ в A.
	stream.dispatchBar(createTestCandle(symbol, 101.0, 102.0, 100.5, 101.5, 1200))
	if !subB.WaitForBars(2, 2*time.Second) {
		t.Fatalf("свеча не дошла до B после отписки A: B=%d", len(subB.GetBars()))
	}
	time.Sleep(100 * time.Millisecond) // даём время на НЕДОСТАВКУ (нет нового бара в A)
	if got := len(subA.GetBars()); got != 1 {
		t.Fatalf("после Unsubscribe(A) подписчик A получил свечи (утечка): %d", got)
	}

	t.Logf("✅ отписка A остановила доставку только A, стрим жив для B")
}

// ============================================================
// 5. ОСНОВНОЙ ТЕСТ-КЕЙС: ПРОВЕРКА ОТПРАВКИ БАРОВ В ПОДПИСЧИКА
// ============================================================

// TestProviderSendsBarsToSubscriber — основной тест на отправку баров
func TestProviderSendsBarsToSubscriber(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// 3. Создаем и подписываем тестового подписчика
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber, symbol)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// 4. Отправляем тестовые бары через dispatchBar стрима
	stream := provider.streams[symbol]
	testBars := []*store.PriceCandle{
		createTestCandle(symbol, 100.0, 101.5, 99.5, 101.0, 1000),
		createTestCandle(symbol, 101.0, 102.0, 100.5, 101.5, 1200),
		createTestCandle(symbol, 101.5, 103.0, 101.0, 102.5, 1500),
	}

	for _, bar := range testBars {
		stream.dispatchBar(bar)
	}

	// 5. Ждем получения баров подписчиком
	if !subscriber.WaitForBars(len(testBars), 2*time.Second) {
		t.Fatalf("таймаут ожидания баров: получено %d из %d", len(subscriber.GetBars()), len(testBars))
	}

	// 6. Проверяем полученные бары
	received := subscriber.GetBars()
	if len(received) != len(testBars) {
		t.Fatalf("ожидалось %d баров, получено %d", len(testBars), len(received))
	}

	for i, price := range received {
		if price == nil {
			t.Errorf("бар %d: Candle == nil", i)
			continue
		}

		if price.Open != testBars[i].Open {
			t.Errorf("бар %d: Open = %f, ожидалось %f", i, price.Open, testBars[i].Open)
		}
		if price.Close != testBars[i].Close {
			t.Errorf("бар %d: Close = %f, ожидалось %f", i, price.Close, testBars[i].Close)
		}
	}

	t.Logf("✅ Успешно получено %d баров подписчиком", len(received))
}

// TestMultipleSubscribers — проверка рассылки нескольким подписчикам одного стрима
func TestMultipleSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// Создаем нескольких подписчиков
	subscribers := []*TestSubscriber{
		NewTestSubscriber(),
		NewTestSubscriber(),
		NewTestSubscriber(),
	}

	for _, sub := range subscribers {
		err = provider.Subscribe(sub, symbol)
		if err != nil {
			t.Fatalf("ошибка подписки: %v", err)
		}
	}

	// Отправляем один бар через стрим
	stream := provider.streams[symbol]
	stream.dispatchBar(createTestCandle(symbol, 100.0, 101.5, 99.5, 101.0, 1000))

	// Ждем получения всеми подписчиками
	time.Sleep(100 * time.Millisecond)

	// Проверяем, что каждый подписчик получил бар
	for i, sub := range subscribers {
		bars := sub.GetBars()
		if len(bars) != 1 {
			t.Errorf("подписчик %d: ожидался 1 бар, получено %d", i, len(bars))
		}
	}

	t.Logf("✅ Все %d подписчиков получили бар", len(subscribers))
}

// TestProviderStopWithSubscribers — проверка остановки символа с подписчиками
func TestProviderStopWithSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}

	// Подписываем подписчика
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber, symbol)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	stream := provider.streams[symbol]

	// Отправляем бар до остановки
	stream.dispatchBar(createTestCandle(symbol, 100, 101, 99, 100, 1000))
	time.Sleep(50 * time.Millisecond)

	// Проверяем, что бар получен
	bars := subscriber.GetBars()
	if len(bars) != 1 {
		t.Errorf("ожидался 1 бар до остановки, получено %d", len(bars))
	}

	// Останавливаем символ
	err = provider.Stop(symbol)
	if err != nil {
		t.Fatalf("ошибка остановки: %v", err)
	}

	// Проверяем, что символ остановлен
	if provider.IsRunning(symbol) {
		t.Error("символ должен быть остановлен")
	}

	// Пытаемся отправить бар после остановки — подписчик не должен его получить
	stream.dispatchBar(createTestCandle(symbol, 200, 201, 199, 200, 1000))
	time.Sleep(50 * time.Millisecond)

	bars = subscriber.GetBars()
	if len(bars) != 1 {
		t.Errorf("подписчик не должен получать бары после остановки, получено %d", len(bars))
	}
}

// TestProviderReconnectsAfterChannelClose — проверка механизма переподключения:
// после разрыва соединения (закрытие канала) провайдер создаёт новый стрим и продолжает
// доставлять бары подписчику. Тайминг детерминирован через WithClock/immediateAfter.
func TestProviderReconnectsAfterChannelClose(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Каждый вызов NewBarStreamWithChannel возвращает новый канал — так можно закрыть
	// первый (имитировать разрыв) и проверить, что провайдер перешёл на новый.
	var mu sync.Mutex
	var channels []chan *store.PriceCandle

	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()

	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
			ch := make(chan *store.PriceCandle, 10)
			mu.Lock()
			channels = append(channels, ch)
			mu.Unlock()
			return barStream, ch
		}).
		AnyTimes()

	provider := NewRealtimePriceCandleProvider(creator, WithClock(immediateAfter))

	ctx := context.Background()
	symbol := "CRU6@RTSX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	if err := provider.Run(ctx, symbol, timeframe, "test-robot", nil); err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	subscriber := NewTestSubscriber()
	if err := provider.Subscribe(subscriber, symbol); err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// Отправляем бар по первому стриму и ждём доставку.
	mu.Lock()
	if len(channels) != 1 {
		t.Fatalf("ожидался один созданный стрим, получено %d", len(channels))
	}
	firstCh := channels[0]
	mu.Unlock()

	firstCh <- createTestCandle(symbol, 100, 101, 99, 100, 1000)
	if !subscriber.WaitForBars(1, 2*time.Second) {
		t.Fatalf("первый бар не доставлен подписчику")
	}

	// Имитация разрыва соединения: закрываем канал первого стрима.
	close(firstCh)

	// Ждём, пока провайдер не пересоздаст стрим (переподключение).
	deadline := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := len(channels)
		mu.Unlock()
		if n >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("не произошло переподключение: создано стримов %d", n)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if !provider.IsRunning(symbol) {
		t.Fatal("символ должен оставаться запущенным после переподключения")
	}

	// Новый стрим должен продолжать доставлять бары.
	mu.Lock()
	newCh := channels[1]
	mu.Unlock()

	newCh <- createTestCandle(symbol, 200, 201, 199, 200, 1000)
	if !subscriber.WaitForBars(2, 2*time.Second) {
		t.Fatalf("бар после переподключения не доставлен: получено %d из 2", len(subscriber.GetBars()))
	}

	// Stop после разрыва не должен паниковать (защита от двойного close стрима).
	if err := provider.Stop(symbol); err != nil {
		t.Fatalf("ошибка остановки после переподключения: %v", err)
	}
	if provider.IsRunning(symbol) {
		t.Error("символ должен быть остановлен")
	}
}

// TestProviderGivesUpAfterMaxReconnectAttempts — при повторных разрывах провайдер делает
// не более cfg.MaxAttempts переподключений с нарастающим backoff, после чего
// прекращает попытки, зовёт onLost и перестаёт быть запущенным (AC-HAPPY.7/12).
func TestProviderGivesUpAfterMaxReconnectAttempts(t *testing.T) {
	const maxAttempts = 3
	cfg := ReconnectConfig{
		InitialBackoff: time.Millisecond,
		MaxBackoff:     time.Millisecond,
		MaxAttempts:    maxAttempts,
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	var mu sync.Mutex
	var channels []chan *store.PriceCandle

	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()

	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
			ch := make(chan *store.PriceCandle, 10)
			mu.Lock()
			channels = append(channels, ch)
			mu.Unlock()
			return barStream, ch
		}).
		AnyTimes()

	// Детерминированный тайминг: immediateAfter — без реального backoff и time.Sleep (находка №2).
	provider := NewRealtimePriceCandleProvider(creator, WithReconnect(cfg), WithClock(immediateAfter))

	// Обработчик потери потока цен (onLost параметром Run, реализация B) — приложение должно остановиться.
	var lostCalled int
	var lostMu sync.Mutex
	onLost := func() {
		lostMu.Lock()
		lostCalled++
		lostMu.Unlock()
	}

	ctx := context.Background()
	symbol := "CRU6@RTSX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	if err := provider.Run(ctx, symbol, timeframe, "test-robot", onLost); err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// Последовательно закрываем каждый новый стрим, провоцируя разрывы до исчерпания попыток.
	closedIdx := 0
	deadline := time.Now().Add(3 * time.Second)
	for provider.IsRunning(symbol) {
		mu.Lock()
		n := len(channels)
		latest := -1
		if n > closedIdx {
			latest = closedIdx
		}
		mu.Unlock()

		if latest >= 0 {
			mu.Lock()
			ch := channels[latest]
			mu.Unlock()
			close(ch)
			closedIdx++
			continue
		}

		if time.Now().After(deadline) {
			t.Fatal("провайдер не остановился после исчерпания попыток переподключения")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Итоговое число созданных стримов = 1 (первичный) + MaxAttempts (попытки).
	mu.Lock()
	created := len(channels)
	mu.Unlock()
	if created != maxAttempts+1 {
		t.Errorf("ожидалось %d созданных стримов (1+попытки), получено %d", maxAttempts+1, created)
	}

	if provider.IsRunning(symbol) {
		t.Error("символ должен перестать быть запущенным после исчерпания попыток")
	}

	// onLost должен быть вызван ровно один раз.
	lostMu.Lock()
	got := lostCalled
	lostMu.Unlock()
	if got != 1 {
		t.Errorf("onLost вызван %d раз, ожидался 1", got)
	}

	// Повторный Stop должен быть безопасным.
	if err := provider.Stop(); err != nil {
		t.Fatalf("ошибка остановки после исчерпания попыток: %v", err)
	}
}

// TestConcurrentSubscribers — проверка конкурентной подписки на один стрим
func TestConcurrentSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe, "test-robot", nil)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	var wg sync.WaitGroup
	subCount := 20

	// Конкурентно подписываем
	for i := 0; i < subCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sub := NewTestSubscriber()
			err := provider.Subscribe(sub, symbol)
			if err != nil {
				t.Errorf("ошибка подписки для подписчика %d: %v", id, err)
			}
		}(i)
	}

	wg.Wait()

	// Проверяем количество подписчиков в стриме
	stream := provider.streams[symbol]
	stream.mu.RLock()
	count := len(stream.subscribers)
	stream.mu.RUnlock()

	if count != subCount {
		t.Errorf("ожидалось %d подписчиков, получено %d", subCount, count)
	}

	t.Logf("✅ Успешно подписано %d подписчиков конкурентно", count)
}

// ============================================================
// 6. MULTI-SYMBOL ТЕСТЫ (t-25, фаза 2)
// ============================================================

// perSymbolClient — мок-клиент, возвращающий ОТДЕЛЬНЫЙ канал баров для каждого символа.
// Позволяет доставлять свечи конкретного символа в нужный стрим.
type perSymbolClient struct {
	creator  *MockBarStreamCreator
	mu       sync.Mutex
	channels map[string]chan *store.PriceCandle
}

func newPerSymbolRealtimeClient(ctrl *gomock.Controller) *perSymbolClient {
	c := &perSymbolClient{channels: make(map[string]chan *store.PriceCandle)}
	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()
	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
			ch := make(chan *store.PriceCandle, 10)
			c.mu.Lock()
			c.channels[symbol] = ch
			c.mu.Unlock()
			return barStream, ch
		}).
		AnyTimes()
	c.creator = creator
	return c
}

func (c *perSymbolClient) chanFor(symbol string) chan *store.PriceCandle {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.channels[symbol]
}

// --- task-2.1: роутинг, защита Ticker, fan-in ---

// TestProviderMultiSymbol_EachGetsOwnCandles — AC-HAPPY.1: в одном провайдере два символа,
// каждый подписчик получает ТОЛЬКО свечи своего символа (без перекрёстной рассылки).
func TestProviderMultiSymbol_EachGetsOwnCandles(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctx := context.Background()
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	symbolA := "SBER@MISX"
	symbolB := "VTBR@MISX"

	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctx, symbolB, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	subA := NewTestSubscriber()
	subB := NewTestSubscriber()
	if err := provider.Subscribe(subA, symbolA); err != nil {
		t.Fatalf("Subscribe(A): %v", err)
	}
	if err := provider.Subscribe(subB, symbolB); err != nil {
		t.Fatalf("Subscribe(B): %v", err)
	}

	// Доставляем свечу символа A.
	client.chanFor(symbolA) <- createTestCandle(symbolA, 100, 101, 99, 100, 1000)
	if !subA.WaitForBars(1, 2*time.Second) {
		t.Fatal("subA не получил свечу A")
	}
	// subB не должен получить свечу A.
	time.Sleep(50 * time.Millisecond)
	if got := len(subB.GetBars()); got != 0 {
		t.Fatalf("subB получил свечу символа A (перекрёстная рассылка): %d", got)
	}

	// Доставляем свечу символа B.
	client.chanFor(symbolB) <- createTestCandle(symbolB, 200, 201, 199, 200, 1000)
	if !subB.WaitForBars(1, 2*time.Second) {
		t.Fatal("subB не получил свечу B")
	}
	// subA по-прежнему должен иметь ровно 1 (свою) свечу.
	if got := len(subA.GetBars()); got != 1 {
		t.Fatalf("subA получил свечу символа B: %d", got)
	}
}

// TestProviderMultiSymbol_TickerRoutingGuard — AC-HAPPY.2/10: dispatchBar сверяет
// candle.Ticker == stream.ticker и пропускает чужую свечу.
func TestProviderMultiSymbol_TickerRoutingGuard(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	defer provider.Stop()

	subA := NewTestSubscriber()
	if err := provider.Subscribe(subA, symbolA); err != nil {
		t.Fatalf("Subscribe(A): %v", err)
	}

	stream := provider.streams[symbolA]

	// Чужая свеча (тикер B) в стрим A — должна быть отброшена.
	stream.dispatchBar(createTestCandle("VTBR@MISX", 9, 9, 9, 9, 1))
	time.Sleep(50 * time.Millisecond)
	if got := len(subA.GetBars()); got != 0 {
		t.Fatalf("чужой бар доставлен подписчику A: %d", got)
	}

	// Своя свеча проходит.
	stream.dispatchBar(createTestCandle(symbolA, 100, 101, 99, 100, 1000))
	if !subA.WaitForBars(1, 2*time.Second) {
		t.Fatal("своя свеча не доставлена")
	}
}

// TestProviderMultiSymbol_FanIn — AC-HAPPY.11: несколько разных подписчиков на один стрим
// получают свечи символа; повторный Run на тот же символ отклоняется (AC-EDGE.2).
func TestProviderMultiSymbol_FanIn(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	defer provider.Stop()

	sub1 := NewTestSubscriber()
	sub2 := NewTestSubscriber()
	if err := provider.Subscribe(sub1, symbolA); err != nil {
		t.Fatalf("Subscribe(sub1,A): %v", err)
	}
	if err := provider.Subscribe(sub2, symbolA); err != nil {
		t.Fatalf("Subscribe(sub2,A): %v", err)
	}

	client.chanFor(symbolA) <- createTestCandle(symbolA, 100, 101, 99, 100, 1000)
	if !sub1.WaitForBars(1, 2*time.Second) || !sub2.WaitForBars(1, 2*time.Second) {
		t.Fatal("не все подписчики стрима A получили свечу")
	}

	// Второй Run на тот же символ — shared-join (AC-HAPPY.6): присоединение владельца, не ошибка.
	ctx2 := context.Background()
	if err := provider.Run(ctx2, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("ожидался успешный shared-join при повторном Run на тот же символ, got %v", err)
	}
}

// --- task-2.2: reconnect/эскалация, изоляция, детерминированный тайминг ---

// TestProviderMultiSymbol_StopOneKeepsOther — AC-HAPPY.4: Stop(A) не трогает B.
func TestProviderMultiSymbol_StopOneKeepsOther(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctx := context.Background()
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	symbolA := "SBER@MISX"
	symbolB := "VTBR@MISX"
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctx, symbolB, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}
	subB := NewTestSubscriber()
	if err := provider.Subscribe(subB, symbolB); err != nil {
		t.Fatalf("Subscribe(B): %v", err)
	}

	if err := provider.Stop(symbolA); err != nil {
		t.Fatalf("Stop(A): %v", err)
	}

	if provider.IsRunning(symbolA) {
		t.Error("символ A должен быть остановлен")
	}
	if !provider.IsRunning(symbolB) {
		t.Error("символ B должен продолжать работать")
	}

	// B продолжает получать свечи.
	client.chanFor(symbolB) <- createTestCandle(symbolB, 200, 201, 199, 200, 1000)
	if !subB.WaitForBars(1, 2*time.Second) {
		t.Fatal("символ B не получает свечи после остановки A")
	}
}

// TestProviderMultiSymbol_ExhaustionIsolates — AC-HAPPY.6/7, AC-HAPPY.12: исчерпание reconnect
// символа A зовёт ТОЛЬКО его onLost и не трогает символ B; тайминг детерминирован (WithClock).
func TestProviderMultiSymbol_ExhaustionIsolates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	cfg := ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 2}
	provider := NewRealtimePriceCandleProvider(client.creator, WithReconnect(cfg), WithClock(immediateAfter))

	ctx := context.Background()
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	symbolA := "SBER@MISX"
	symbolB := "VTBR@MISX"

	var lostACalled, lostBCalled int
	var lostMu sync.Mutex
	onLostA := func() { lostMu.Lock(); lostACalled++; lostMu.Unlock() }
	onLostB := func() { lostMu.Lock(); lostBCalled++; lostMu.Unlock() }

	if err := provider.Run(ctx, symbolA, tf, "test-robot", onLostA); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctx, symbolB, tf, "test-robot", onLostB); err != nil {
		t.Fatalf("Run(B): %v", err)
	}
	subB := NewTestSubscriber()
	if err := provider.Subscribe(subB, symbolB); err != nil {
		t.Fatalf("Subscribe(B): %v", err)
	}

	// Исчерпываем A: последовательно закрываем каналы A (immediateAfter — мгновенно).
	var lastClosed chan *store.PriceCandle
	deadline := time.Now().Add(3 * time.Second)
	for provider.IsRunning(symbolA) {
		ch := client.chanFor(symbolA)
		if ch != nil && ch != lastClosed {
			lastClosed = ch
			close(ch)
			continue
		}
		if time.Now().After(deadline) {
			t.Fatal("символ A не исчерпал reconnect")
		}
		time.Sleep(time.Millisecond)
	}

	if provider.IsRunning(symbolA) {
		t.Error("символ A должен быть остановлен после исчерпания")
	}
	if !provider.IsRunning(symbolB) {
		t.Error("символ B должен продолжать работать после исчерпания A")
	}

	lostMu.Lock()
	la, lb := lostACalled, lostBCalled
	lostMu.Unlock()
	if la != 1 {
		t.Errorf("onLost(A) вызван %d раз, ожидался 1", la)
	}
	if lb != 0 {
		t.Errorf("onLost(B) не должен вызываться, вызван %d раз", lb)
	}

	// B продолжает получать свечи.
	client.chanFor(symbolB) <- createTestCandle(symbolB, 200, 201, 199, 200, 1000)
	if !subB.WaitForBars(1, 2*time.Second) {
		t.Fatal("символ B не получает свечи после исчерпания A")
	}
}

// TestProviderMultiSymbol_CancelCtxStopsOnlySymbol — AC-EDGE.10: отмена внешнего ctx Run(A)
// останавливает ТОЛЬКО символ A (watcher → Stop(A), не глобальный Stop()).
func TestProviderMultiSymbol_CancelCtxStopsOnlySymbol(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	tf := marketdata.TimeFrame_TIME_FRAME_M1
	ctxA, cancelA := context.WithCancel(context.Background())
	symbolA := "SBER@MISX"
	symbolB := "VTBR@MISX"
	if err := provider.Run(ctxA, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(context.Background(), symbolB, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	cancelA()

	// Ждём остановки A по отмене его ctx.
	deadline := time.Now().Add(2 * time.Second)
	for provider.IsRunning(symbolA) {
		if time.Now().After(deadline) {
			t.Fatal("символ A не остановился по отмене ctx")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !provider.IsRunning(symbolB) {
		t.Error("символ B должен продолжать работать после отмены ctx A")
	}
}

// --- task-2.3: жизненный цикл подписчиков/стопов, гонки и утечки ---

// TestProviderUnsubscribeLastSubscriberStreamLives — AC-EDGE.9: отписка последнего подписчика
// не закрывает стрим (владелец — Run), повторная подписка получает свечи того же стрима.
func TestProviderUnsubscribeLastSubscriberStreamLives(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	defer provider.Stop()

	sub := NewTestSubscriber()
	if err := provider.Subscribe(sub, symbolA); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	firstStream := provider.streams[symbolA]

	if err := provider.Unsubscribe(sub, symbolA); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	if !provider.IsRunning(symbolA) {
		t.Fatal("стрим не должен закрываться при отписке последнего подписчика (AC-EDGE.9)")
	}

	// Повторная подписка на тот же живой стрим работает.
	if err := provider.Subscribe(sub, symbolA); err != nil {
		t.Fatalf("повторная Subscribe: %v", err)
	}
	if provider.streams[symbolA] != firstStream {
		t.Error("повторная подписка должна использовать тот же живой стрим")
	}

	firstStream.dispatchBar(createTestCandle(symbolA, 100, 101, 99, 100, 1000))
	if !sub.WaitForBars(1, 2*time.Second) {
		t.Fatal("повторно подписанный подписчик не получил свечу")
	}
}

// TestProviderRepeatSubscribe_SameSubscriberError — AC-EDGE.3: повторный Subscribe того же
// (subscriber, symbol) — ошибка; другой подписчик — допустим (fan-in).
func TestProviderRepeatSubscribe_SameSubscriberError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	defer provider.Stop()

	sub := NewTestSubscriber()
	if err := provider.Subscribe(sub, symbolA); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if err := provider.Subscribe(sub, symbolA); err == nil {
		t.Error("ожидалась ошибка при повторной подписке того же подписчика")
	}
	if err := provider.Subscribe(NewTestSubscriber(), symbolA); err != nil {
		t.Error("другой подписчик на тот же стрим допустим (fan-in)")
	}
}

// TestProviderStopIdempotent — AC-EDGE.6/7: Stop(symbol) на отсутствующий и повторный — no-op без panic.
func TestProviderStopIdempotent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	// Stop несуществующего символа — no-op.
	if err := provider.Stop("NONEXIST@MISX"); err != nil {
		t.Fatalf("Stop(несуществующий) не должен быть ошибкой: %v", err)
	}

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	// Повторный Stop — идемпотентен (без panic на double close).
	if err := provider.Stop(symbolA); err != nil {
		t.Fatalf("Stop(A) #1: %v", err)
	}
	if err := provider.Stop(symbolA); err != nil {
		t.Fatalf("Stop(A) #2 должен быть no-op: %v", err)
	}
}

// TestProviderRunOnCancelledCtx — AC-EDGE.13: Run с уже отменённым ctx возвращает nil
// и останавливает символ (watcher → Stop(symbol)), без утечки горутин.
func TestProviderRunOnCancelledCtx(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run на отменённом ctx должен вернуть nil: %v", err)
	}

	// Ждём, пока watcher остановит символ.
	deadline := time.Now().Add(2 * time.Second)
	for provider.IsRunning(symbolA) {
		if time.Now().After(deadline) {
			t.Fatal("символ не остановлен после Run на отменённом ctx")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestProviderRunAfterGlobalStop — AC-ERR.1: Run после глобального Stop() — ошибка (p.ctx.Err()).
func TestProviderRunAfterGlobalStop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	if err := provider.Stop(); err != nil {
		t.Fatalf("Stop(): %v", err)
	}

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err == nil {
		t.Error("ожидалась ошибка: провайдер остановлен (AC-ERR.1)")
	}
}

// TestProviderStopNoRecreate — AC-ERR.5: после Stop(A) runReader завершается и стрим НЕ
// пересоздаётся (число NewBarStreamWithChannel не растёт).
func TestProviderStopNoRecreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}

	countCh := func() int {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.channels)
	}
	if got := countCh(); got != 1 {
		t.Fatalf("ожидался 1 стрим, получено %d", got)
	}

	if err := provider.Stop(symbolA); err != nil {
		t.Fatalf("Stop(A): %v", err)
	}
	// Небольшая пауза: runReader/reconnect (если бы оживлял) успел бы создать новый стрим.
	time.Sleep(50 * time.Millisecond)
	if got := countCh(); got != 1 {
		t.Errorf("после Stop(A) не должно быть пересоздания стрима, каналов %d", got)
	}
}

// TestProviderStopExhaustedSymbolNoLeak — AC-ERR.4: исчерпанный символ отцеплен, его очереди
// чищены без утечки горутин; свечи не раздаются.
func TestProviderStopExhaustedSymbolNoLeak(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	cfg := ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 1}
	provider := NewRealtimePriceCandleProvider(client.creator, WithReconnect(cfg), WithClock(immediateAfter))

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	subA := NewTestSubscriber()
	if err := provider.Subscribe(subA, symbolA); err != nil {
		t.Fatalf("Subscribe(A): %v", err)
	}

	// Исчерпываем A (MaxAttempts=1 → исчезнет после 2 закрытий).
	var lastClosed chan *store.PriceCandle
	deadline := time.Now().Add(3 * time.Second)
	for provider.IsRunning(symbolA) {
		ch := client.chanFor(symbolA)
		if ch != nil && ch != lastClosed {
			lastClosed = ch
			close(ch)
			continue
		}
		if time.Now().After(deadline) {
			t.Fatal("символ A не исчерпал reconnect")
		}
		time.Sleep(time.Millisecond)
	}

	// Стрим отцеплен — IsRunning(A) == false.
	if provider.IsRunning(symbolA) {
		t.Fatal("символ A должен быть отцеплен после исчерпания")
	}

	// Идемпотентный Stop исчерпанного символа не должен паниковать.
	if err := provider.Stop(symbolA); err != nil {
		t.Fatalf("Stop(A) после исчерпания: %v", err)
	}
}

// TestProviderConcurrentStopAndStop — AC-ERR.6: конкурентные Stop(symbol)+Stop() не дают
// двойного close и паники.
func TestProviderConcurrentStopAndStop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctx := context.Background()
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, "SBER@MISX", tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctx, "VTBR@MISX", tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _ = provider.Stop("SBER@MISX") }()
	go func() { defer wg.Done(); _ = provider.Stop() }()
	wg.Wait()

	// Всё остановлено.
	if provider.IsRunning("SBER@MISX") || provider.IsRunning("VTBR@MISX") {
		t.Error("все символы должны быть остановлены")
	}
}

// TestProviderConcurrentDispatchAndUnsubscribe — AC-EDGE.11/12: конкурентные dispatchBar и
// Unsubscribe не дают panic/гонок (очередь не закрывается, send по sq.ctx.Done() отменяется).
func TestProviderConcurrentDispatchAndUnsubscribe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbolA := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctx, symbolA, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	defer provider.Stop()

	sub := NewTestSubscriber()
	if err := provider.Subscribe(sub, symbolA); err != nil {
		t.Fatalf("Subscribe(A): %v", err)
	}
	stream := provider.streams[symbolA]

	var wg sync.WaitGroup
	stop := make(chan struct{})
	// dispatchBar в цикле, пока не скажут стоп.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				stream.dispatchBar(createTestCandle(symbolA, 100, 101, 99, 100, 1000))
			}
		}
	}()

	// Отписываем и переподписываем, пока идёт dispatch.
	time.Sleep(10 * time.Millisecond)
	_ = provider.Unsubscribe(sub, symbolA)
	_ = provider.Subscribe(sub, symbolA)
	_ = provider.Unsubscribe(sub, symbolA)

	close(stop)
	wg.Wait()
}

// TestProviderRun_EmptyTickerError — AC-EDGE.5: если ticker не извлекается из symbol,
// стрим не создаётся и Run возвращает error. Подбираем symbol вида "@MIC", который
// проходит проверку формата (содержит @), но не даёт ticker (regexp не находит тикер).
func TestProviderRun_EmptyTickerError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	creator, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(creator)

	symbol := "@MIC" // начинается с @ → GetTickerFromSymbol вернёт ""
	if err := provider.Run(context.Background(), symbol, marketdata.TimeFrame_TIME_FRAME_M1, "test-robot", nil); err == nil {
		t.Fatal("Run с пустым ticker должен вернуть error (AC-EDGE.5)")
	}
	if provider.IsRunning(symbol) {
		t.Error("стрим не должен создаваться при пустом ticker")
	}
}

// TestProviderSubscribe_StoppedSymbolError — AC-ERR.2: Subscribe на остановленный символ —
// error. В реальном сценарии остановленный стрим удаляется из streams (тогда срабатывает
// AC-EDGE.1), поэтому ветку s.stopped покрываем напрямую, положив в карту стрим со stopped=true.
func TestProviderSubscribe_StoppedSymbolError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	creator, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(creator)

	symbol := "SBER@MISX"
	sctx, scancel := context.WithCancel(context.Background())
	s := &symbolStream{symbol: symbol, ctx: sctx, cancel: scancel, stopped: true}
	provider.mu.Lock()
	provider.streams[symbol] = s
	provider.mu.Unlock()

	sub := NewTestSubscriber()
	err := provider.Subscribe(sub, symbol)
	if err == nil {
		t.Fatal("Subscribe на остановленный символ должен вернуть error (AC-ERR.2)")
	}
	if !strings.Contains(err.Error(), "остановлен") {
		t.Errorf("ожидалось сообщение об остановленном стриме, получено: %v", err)
	}
	// После ошибки подписка не создаёт воркер — stream'у нечего доставлять.
	s.mu.RLock()
	n := len(s.subscribers)
	s.mu.RUnlock()
	if n != 0 {
		t.Errorf("подписка не должна была добавить подписчика, добавлено %d", n)
	}
}

// --- t-24 shared-stream: N владельцев на один символ (AC-HAPPY.6) ---

// TestProvider_SharedOwners_ReleaseLastTearsDown — два владельца на один символ; Release одного не гасит
// стрим, реальный teardown — на последнем владельце.
func TestProvider_SharedOwners_ReleaseLastTearsDown(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()

	symbol := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctxA, symbol, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	// Второй владелец делит тот же стрим (не создаёт новый поток).
	if err := provider.Run(ctxB, symbol, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	// Release одного владельца — стрим жив (другой владелец остаётся).
	if err := provider.Release(ctxA, symbol); err != nil {
		t.Fatalf("Release(A): %v", err)
	}
	if !provider.IsRunning(symbol) {
		t.Fatal("стрим должен жить после Release первого владельца (есть второй)")
	}

	// Release последнего владельца — teardown.
	if err := provider.Release(ctxB, symbol); err != nil {
		t.Fatalf("Release(B): %v", err)
	}
	if provider.IsRunning(symbol) {
		t.Fatal("стрим должен быть остановлен после Release последнего владельца")
	}
}

// TestProvider_SharedOwners_CancelOwnerCtxKeepsStream — отмена ctx одного владельца эквивалентна Release:
// освобождает ТОЛЬКО его владение, стрим жилё для соседа (AC-HAPPY.5/6).
func TestProvider_SharedOwners_CancelOwnerCtxKeepsStream(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client.creator)

	ctxA, cancelA := context.WithCancel(context.Background())
	ctxB := context.Background()

	symbol := "SBER@MISX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	if err := provider.Run(ctxA, symbol, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctxB, symbol, tf, "test-robot", nil); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	// Отмена ctx первого владельца → наблюдатель Release(A); стрим жив для B.
	cancelA()
	deadline := time.Now().Add(2 * time.Second)
	for provider.IsRunning(symbol) && time.Now().Before(deadline) {
		// владелец A отпускается асинхронно наблюдателем; стрим остаётся (B)
		time.Sleep(time.Millisecond)
	}
	if !provider.IsRunning(symbol) {
		t.Fatal("стрим должен остаться после отмены ctx одного владельца")
	}
}

// TestProvider_SharedOwners_BroadcastOnLost — реальная потеря потока (reconnect исчерпан) рассылает
// onLost ВСЕМ владельцам символа (shared-stream: без цен — все эскалируются, AC-EDGE.5/12).
func TestProvider_SharedOwners_BroadcastOnLost(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client := newPerSymbolRealtimeClient(ctrl)
	cfg := ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 2}
	provider := NewRealtimePriceCandleProvider(client.creator, WithReconnect(cfg), WithClock(immediateAfter))

	// ВАЖНО: контексты владельцев РАЗЛИЧНЫ (в проде у каждого робота свой дочерний ctx). Использование
	// context.Background() для обоих склеило бы их (dedup владельцев по ctx), оставив одного владельца.
	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	symbol := "SBER@MISX"

	var lostACalled, lostBCalled int32
	onLostA := func() { atomic.AddInt32(&lostACalled, 1) }
	onLostB := func() { atomic.AddInt32(&lostBCalled, 1) }

	if err := provider.Run(ctxA, symbol, tf, "test-robot", onLostA); err != nil {
		t.Fatalf("Run(A): %v", err)
	}
	if err := provider.Run(ctxB, symbol, tf, "test-robot", onLostB); err != nil {
		t.Fatalf("Run(B): %v", err)
	}

	// Исчерпываем reconnect (immediateAfter — мгновенно), пока стрим жив.
	var lastClosed chan *store.PriceCandle
	deadline := time.Now().Add(3 * time.Second)
	for provider.IsRunning(symbol) {
		ch := client.chanFor(symbol)
		if ch != nil && ch != lastClosed {
			lastClosed = ch
			close(ch)
			continue
		}
		if time.Now().After(deadline) {
			t.Fatal("символ не исчерпал reconnect")
		}
		time.Sleep(time.Millisecond)
	}

	if got := atomic.LoadInt32(&lostACalled); got != 1 {
		t.Errorf("onLost(A) вызван %d раз, ожидался 1", got)
	}
	if got := atomic.LoadInt32(&lostBCalled); got != 1 {
		t.Errorf("onLost(B) вызван %d раз, ожидался 1 (broadcast всем владельцам)", got)
	}
}

// ——— task-4.2: ценовые метрики провайдера (t-26, C.9/C.10, AC-HAPPY.4) ———

// spyPriceStreamMetrics — шпион ценовых метрик: фиксирует эмиссии по владельцам (robotID, symbol).
// Реализует PriceStreamMetrics структурно, чтобы провайдер эмиттил на него во время reconnect/исчерпания.
type spyPriceStreamMetrics struct {
	mu        sync.Mutex
	lost      []string // "robotID/symbol"
	reconnect []string
	exhausted []string
}

func (s *spyPriceStreamMetrics) StreamLost(robotID, symbol string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lost = append(s.lost, robotID+"/"+symbol)
}
func (s *spyPriceStreamMetrics) StreamReconnected(robotID, symbol string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconnect = append(s.reconnect, robotID+"/"+symbol)
}
func (s *spyPriceStreamMetrics) StreamReconnectExhausted(robotID, symbol string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exhausted = append(s.exhausted, robotID+"/"+symbol)
}
func (s *spyPriceStreamMetrics) snapshot() (lost, rec, exh []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.lost...), append([]string(nil), s.reconnect...), append([]string(nil), s.exhausted...)
}

// rateCount подсчитывает вхождения "robotID/symbol" в срезе (без конкурентности — снимок уже снят).
func rateCount(ss []string, key string) int {
	n := 0
	for _, v := range ss {
		if v == key {
			n++
		}
	}
	return n
}

// TestProviderMetrics_LostReconnected — разрыв стрима символа эмиттит StreamLost всем владельцам
// (shared-stream), успешный реконнект — StreamReconnected всем владельцам (t-26 C.9/C.10, AC-HAPPY.4).
func TestProviderMetrics_LostReconnected(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	var mu sync.Mutex
	var channels []chan *store.PriceCandle
	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()
	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
			ch := make(chan *store.PriceCandle, 10)
			mu.Lock()
			channels = append(channels, ch)
			mu.Unlock()
			return barStream, ch
		}).
		AnyTimes()

	spy := &spyPriceStreamMetrics{}
	provider := NewRealtimePriceCandleProvider(creator, WithClock(immediateAfter))
	provider.SetPriceStreamMetrics(spy)

	symbol := "CRU6@RTSX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1

	// Два владельца на ОДИН символ (shared-stream) — должна получить события потери/реконнекта ОБА.
	// ВАЖНО: у каждого робота СВОЙ ctx (attachOwner дедуплицирует по ctx — как в реальном runner).
	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()
	if err := provider.Run(ctxA, symbol, tf, "robot-A", nil); err != nil {
		t.Fatalf("run A: %v", err)
	}
	if err := provider.Run(ctxB, symbol, tf, "robot-B", nil); err != nil {
		t.Fatalf("run B: %v", err)
	}
	defer provider.Stop()

	// Разрыв первого стрима → ожидаем реконнект.
	mu.Lock()
	first := channels[0]
	mu.Unlock()
	close(first)

	// Дождаться успешного реконнекта (появился новый стрим).
	deadline := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := len(channels)
		mu.Unlock()
		if n >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("не произошёл реконнект")
		}
		time.Sleep(10 * time.Millisecond)
	}

	lost, rec, _ := spy.snapshot()
	for _, robot := range []string{"robot-A", "robot-B"} {
		key := robot + "/" + symbol
		if rateCount(lost, key) < 1 {
			t.Errorf("StreamLost для %s не эмитчен", key)
		}
		if rateCount(rec, key) < 1 {
			t.Errorf("StreamReconnected для %s не эмитчен", key)
		}
	}
}

// TestProviderMetrics_Exhausted — исчерпание попыток реконнекта эмиттит StreamReconnectExhausted всем
// владельцам символа (t-26 C.10, AC-HAPPY.4); onLost зовётся (изоляция per-символ сохраняется).
func TestProviderMetrics_Exhausted(t *testing.T) {
	const maxAttempts = 2
	cfg := ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: maxAttempts}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	var mu sync.Mutex
	var channels []chan *store.PriceCandle
	barStream := NewMockBarStreamer(ctrl)
	barStream.EXPECT().Start().AnyTimes()
	barStream.EXPECT().Close().AnyTimes()
	creator := NewMockBarStreamCreator(ctrl)
	creator.EXPECT().
		NewBarStreamWithChannel(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
			ch := make(chan *store.PriceCandle, 10)
			mu.Lock()
			channels = append(channels, ch)
			mu.Unlock()
			return barStream, ch
		}).
		AnyTimes()

	spy := &spyPriceStreamMetrics{}
	provider := NewRealtimePriceCandleProvider(creator, WithReconnect(cfg), WithClock(immediateAfter))
	provider.SetPriceStreamMetrics(spy)

	symbol := "CRU6@RTSX"
	tf := marketdata.TimeFrame_TIME_FRAME_M1
	var lostCalled int
	var lostMu sync.Mutex
	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()
	if err := provider.Run(ctxA, symbol, tf, "robot-A", func() {
		lostMu.Lock()
		lostCalled++
		lostMu.Unlock()
	}); err != nil {
		t.Fatalf("run A: %v", err)
	}
	if err := provider.Run(ctxB, symbol, tf, "robot-B", nil); err != nil {
		t.Fatalf("run B: %v", err)
	}
	defer provider.Stop()

	// Закрываем каждый новый стрим до исчерпания.
	closedIdx := 0
	deadline := time.Now().Add(3 * time.Second)
	for provider.IsRunning(symbol) {
		mu.Lock()
		n := len(channels)
		mu.Unlock()
		if n > closedIdx {
			mu.Lock()
			ch := channels[closedIdx]
			mu.Unlock()
			close(ch)
			closedIdx++
			continue
		}
		if time.Now().After(deadline) {
			t.Fatal("провайдер не исчерпал попытки реконнекта")
		}
		time.Sleep(10 * time.Millisecond)
	}

	_, _, exh := spy.snapshot()
	for _, robot := range []string{"robot-A", "robot-B"} {
		key := robot + "/" + symbol
		if rateCount(exh, key) < 1 {
			t.Errorf("StreamReconnectExhausted для %s не эмитчен", key)
		}
	}
	lostMu.Lock()
	got := lostCalled
	lostMu.Unlock()
	if got != 1 {
		t.Errorf("onLost вызван %d раз, ожидался 1", got)
	}
}
