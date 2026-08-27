package provider

import (
	"context"
	"sync"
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

	if provider.subscribers == nil {
		t.Error("список подписчиков не должен быть nil")
	}

	if provider.running {
		t.Error("провайдер не должен быть запущен после создания")
	}
}

// TestProviderRun — проверка запуска провайдера
func TestProviderRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// 1. Успешный запуск
	err := provider.Run(ctx, symbol, timeframe)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}

	if !provider.IsRunning() {
		t.Error("провайдер должен быть запущен")
	}

	// 2. Попытка запуска с неверным символом
	err = provider.Run(ctx, "INVALID", timeframe)
	if err == nil {
		t.Error("ожидалась ошибка для неверного формата символа")
	}

	// 3. Попытка повторного запуска
	err = provider.Run(ctx, "VTBR@MISX", timeframe)
	if err == nil {
		t.Error("ожидалась ошибка при повторном запуске")
	}

	// 4. Остановка
	err = provider.Stop()
	if err != nil {
		t.Fatalf("ошибка остановки провайдера: %v", err)
	}

	if provider.IsRunning() {
		t.Error("провайдер должен быть остановлен")
	}
}

// TestProviderSubscribe — проверка подписки/отписки
func TestProviderSubscribe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// Запускаем провайдер
	err := provider.Run(ctx, symbol, timeframe)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// 1. Подписка
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// Проверяем, что подписчик добавился
	provider.mu.RLock()
	subCount := len(provider.subscribers)
	provider.mu.RUnlock()

	if subCount != 1 {
		t.Errorf("ожидался 1 подписчик, получено %d", subCount)
	}

	// 2. Подписка без запуска
	provider2 := NewRealtimePriceCandleProvider(client)
	err = provider2.Subscribe(subscriber)
	if err == nil {
		t.Error("ожидалась ошибка подписки на не запущенный провайдер")
	}

	// 3. Отписка
	err = provider.Unsubscribe(subscriber)
	if err != nil {
		t.Fatalf("ошибка отписки: %v", err)
	}

	provider.mu.RLock()
	subCount = len(provider.subscribers)
	provider.mu.RUnlock()

	if subCount != 0 {
		t.Errorf("ожидалось 0 подписчиков, получено %d", subCount)
	}

	// 4. Отписка несуществующего подписчика
	err = provider.Unsubscribe(NewTestSubscriber())
	if err == nil {
		t.Error("ожидалась ошибка при отписке несуществующего подписчика")
	}
}

// ============================================================
// 5. ОСНОВНОЙ ТЕСТ-КЕЙС: ПРОВЕРКА ОТПРАВКИ БАРОВ В ПОДПИСЧИКА
// ============================================================

// TestProviderSendsBarsToSubscriber — основной тест на отправку баров
func TestProviderSendsBarsToSubscriber(t *testing.T) {
	// 1. Создаем мок-клиент и провайдер
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	// 2. Запускаем провайдер
	err := provider.Run(ctx, symbol, timeframe)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}
	defer provider.Stop()

	// 3. Создаем и подписываем тестового подписчика
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// 4. Отправляем тестовые бары через dispatchBar
	testBars := []*store.PriceCandle{
		createTestCandle(100.0, 101.5, 99.5, 101.0, 1000),
		createTestCandle(101.0, 102.0, 100.5, 101.5, 1200),
		createTestCandle(101.5, 103.0, 101.0, 102.5, 1500),
	}

	for _, bar := range testBars {
		provider.dispatchBar(bar)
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

		// Проверяем содержимое
		if price.Open != testBars[i].Open {
			t.Errorf("бар %d: Open = %f, ожидалось %f", i, price.Open, testBars[i].Open)
		}
		if price.Close != testBars[i].Close {
			t.Errorf("бар %d: Close = %f, ожидалось %f", i, price.Close, testBars[i].Close)
		}
	}

	t.Logf("✅ Успешно получено %d баров подписчиком", len(received))
}

// TestMultipleSubscribers — проверка рассылки нескольким подписчикам
func TestMultipleSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe)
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
		err = provider.Subscribe(sub)
		if err != nil {
			t.Fatalf("ошибка подписки: %v", err)
		}
	}

	// Отправляем один бар
	testBar := createTestCandle(100.0, 101.5, 99.5, 101.0, 1000)
	provider.dispatchBar(testBar)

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

// TestProviderStopWithSubscribers — проверка остановки с подписчиками
func TestProviderStopWithSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe)
	if err != nil {
		t.Fatalf("ошибка запуска провайдера: %v", err)
	}

	// Подписываем подписчика
	subscriber := NewTestSubscriber()
	err = provider.Subscribe(subscriber)
	if err != nil {
		t.Fatalf("ошибка подписки: %v", err)
	}

	// Отправляем бар до остановки
	provider.dispatchBar(createTestCandle(100, 101, 99, 100, 1000))
	time.Sleep(50 * time.Millisecond)

	// Проверяем, что бар получен
	bars := subscriber.GetBars()
	if len(bars) != 1 {
		t.Errorf("ожидался 1 бар до остановки, получено %d", len(bars))
	}

	// Останавливаем провайдера
	err = provider.Stop()
	if err != nil {
		t.Fatalf("ошибка остановки: %v", err)
	}

	// Проверяем, что провайдер остановлен
	if provider.IsRunning() {
		t.Error("провайдер должен быть остановлен")
	}

	// Пытаемся отправить бар после остановки — теперь это безопасно
	provider.dispatchBar(createTestCandle(200, 201, 199, 200, 1000))
	time.Sleep(50 * time.Millisecond)

	// Проверяем, что подписчик не получил новый бар
	bars = subscriber.GetBars()
	if len(bars) != 1 {
		t.Errorf("подписчик не должен получать бары после остановки, получено %d", len(bars))
	}
}

// TestConcurrentSubscribers — проверка конкурентной подписки/отписки
func TestConcurrentSubscribers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, _ := newMockRealtimeClient(ctrl)
	provider := NewRealtimePriceCandleProvider(client)

	ctx := context.Background()
	symbol := "SBER@MISX"
	timeframe := marketdata.TimeFrame_TIME_FRAME_M1

	err := provider.Run(ctx, symbol, timeframe)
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
			err := provider.Subscribe(sub)
			if err != nil {
				t.Errorf("ошибка подписки для подписчика %d: %v", id, err)
			}
		}(i)
	}

	wg.Wait()

	// Проверяем количество подписчиков
	provider.mu.RLock()
	count := len(provider.subscribers)
	provider.mu.RUnlock()

	if count != subCount {
		t.Errorf("ожидалось %d подписчиков, получено %d", subCount, count)
	}

	t.Logf("✅ Успешно подписано %d подписчиков конкурентно", count)
}
