package provider

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter/mock"
	gomock "github.com/golang/mock/gomock"
)

func TestValidateInput(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	t.Run("empty ticker returns error", func(t *testing.T) {
		err := validateInput("", from, to)
		assert.ErrorIs(t, err, ErrEmptyTicker)
	})

	t.Run("from equals to returns error", func(t *testing.T) {
		err := validateInput("SBER", from, from)
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("from after to returns error", func(t *testing.T) {
		err := validateInput("SBER", to, from)
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("valid input returns nil error", func(t *testing.T) {
		err := validateInput("SBER", from, to)
		assert.NoError(t, err)
	})
}

// Unit тесты на retry логику с использованием gomock

func TestRetry_SuccessAfterRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	// from=01.04, to=02.04 = 2 дня: 01.04 и 02.04
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// Ожидаем 3 вызова: день 1 (ошибка + успех), день 2 (успех)
	gomock.InOrder(
		// День 1, первая попытка - ошибка
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded),
		// День 1, вторая попытка - успех
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
		// День 2 - успех
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
	)

	provider := NewMoexProvider(mockClient, NewConverter())
	_, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)
	assert.NoError(t, err)
}

func TestRetry_AllRetriesFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	// from=01.04, to=02.04 = 2 дня
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// Все 10 попыток возвращают ошибку для первого дня
	for i := 0; i < maxRetries; i++ {
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded)
	}

	provider := NewMoexProvider(mockClient, NewConverter())
	_, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)
	assert.Error(t, err)
}

// Тесты на Get1MPricesWithProgress

func TestGet1MPricesWithProgress_EmptyTicker(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	provider := NewMoexProvider(nil, NewConverter())

	updateCh := provider.Get1MPricesWithProgress(context.Background(), "", from, to, exporter.Shares, nil)
	update := <-updateCh

	assert.Error(t, update.Error)
	assert.ErrorIs(t, update.Error, ErrEmptyTicker)
}

func TestGet1MPricesWithProgress_InvalidDateRange(t *testing.T) {
	// from after to - invalid date range
	from := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	provider := NewMoexProvider(nil, NewConverter())

	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)
	update := <-updateCh

	assert.Error(t, update.Error)
	assert.ErrorIs(t, update.Error, ErrInvalidDateRange)
}

func TestGet1MPricesWithProgress_SameDayRange(t *testing.T) {
	// from equals to - invalid date range (must be from before to)
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	provider := NewMoexProvider(nil, NewConverter())

	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)
	update := <-updateCh

	assert.Error(t, update.Error)
	assert.ErrorIs(t, update.Error, ErrInvalidDateRange)
}

func TestGet1MPricesWithProgress_AllRetriesFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// from=01.04, to=02.04 = 2 дня (валидный диапазон)
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// Все 10 попыток возвращают ошибку для первого дня
	for range maxRetries {
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded)
	}

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// Получаем обновление с ошибкой
	update := <-updateCh
	assert.Error(t, update.Error)
	assert.Contains(t, update.Error.Error(), "failed to download prices for date 2026-04-01")

	// Канал должен быть закрыт
	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed after error")
}

func TestGet1MPricesWithProgress_SuccessWithProgress(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// День 1 - успех с пустыми данными (выходим из inner loop)
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// День 2 - успех
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1
	update := <-updateCh
	assert.NotNil(t, update.Progress, "progress should not be nil")
	assert.Equal(t, "2026-04-01", update.Progress.CurrentDate)
	assert.Equal(t, 50, update.Progress.Progress) // 1/2 = 50%
	assert.Equal(t, 2, update.Progress.TotalDays)
	assert.Equal(t, 1, update.Progress.ProcessedDays)
	assert.NotNil(t, update.Candles, "candles should not be nil")

	// День 2
	update = <-updateCh
	assert.NotNil(t, update.Progress, "progress should not be nil")
	assert.Equal(t, "2026-04-02", update.Progress.CurrentDate)
	assert.Equal(t, 100, update.Progress.Progress) // 2/2 = 100%
	assert.Equal(t, 2, update.Progress.TotalDays)
	assert.Equal(t, 2, update.Progress.ProcessedDays)
	assert.NotNil(t, update.Candles, "candles should not be nil")

	// Канал закрыт
	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed after completion")
}

func TestGet1MPricesWithProgress_EmptyDays(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// from=01.04, to=02.04 = 2 дня (валидный диапазон)
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// День 1 - успех, но пустой (выходим из inner loop)
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// День 2 - успех, пустой
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1
	update := <-updateCh
	assert.NotNil(t, update.Progress, "progress should not be nil")
	assert.Equal(t, 50, update.Progress.Progress)
	assert.NotNil(t, update.Candles, "candles should not be nil")

	// День 2
	update = <-updateCh
	assert.NotNil(t, update.Progress, "progress should not be nil")
	assert.Equal(t, 100, update.Progress.Progress)
	assert.NotNil(t, update.Candles, "candles should not be nil")
	assert.Empty(t, update.Candles)
}

// Тесты на счётчик HTTP-запросов (AC-HAPPY.1, AC-ERR.2)

func TestGet1MPricesWithProgress_RequestCountIncrements(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC) // 2 дня, но только 1 запрос (пустые данные)

	mockClient := mock.NewMockMoexClient(ctrl)

	// День 1 - успех, пустой ответ (выходим из inner loop)
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// День 2 - успех
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1
	update := <-updateCh
	assert.NotNil(t, update.Progress)
	// После 1-го запроса RequestsMade = 1
	assert.Equal(t, 1, update.Progress.RequestsMade, "First day: RequestsMade should be 1")

	// День 2
	update = <-updateCh
	assert.NotNil(t, update.Progress)
	// После 2-го запроса RequestsMade = 2
	assert.Equal(t, 2, update.Progress.RequestsMade, "Second day: RequestsMade should be 2")

	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed")
}

func TestGet1MPricesWithProgress_RequestCountWithRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC) // 2 дня, но ретраимся на дне 1

	mockClient := mock.NewMockMoexClient(ctrl)

	// Первые 2 попытки для дня 1 - ошибка, третья - успех
	gomock.InOrder(
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded),
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded),
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
		// День 2 - успех
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
	)

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1 - после 3 попыток
	update := <-updateCh
	assert.NotNil(t, update.Progress)
	// После 3 попыток (2 неудачных + 1 успешная) RequestsMade = 3
	assert.Equal(t, 3, update.Progress.RequestsMade, "After day 1: RequestsMade should be 3")

	// День 2 - ещё 1 запрос = итого 4
	update = <-updateCh
	assert.NotNil(t, update.Progress)
	assert.Equal(t, 4, update.Progress.RequestsMade, "After day 2: RequestsMade should be 4")

	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed")
}

func TestGet1MPricesWithProgress_MultipleDaysRequestCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC) // 2 дня

	mockClient := mock.NewMockMoexClient(ctrl)

	// День 1 - успех
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// День 2 - успех
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1
	update := <-updateCh
	assert.Equal(t, 1, update.Progress.RequestsMade, "First day: RequestsMade should be 1")

	// День 2
	update = <-updateCh
	assert.Equal(t, 2, update.Progress.RequestsMade, "Second day: RequestsMade should be 2")

	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed")
}

// TestGet1MPricesWithProgress_SkippedDaysWhenAllDatesLoaded tests when all dates are already loaded
func TestGet1MPricesWithProgress_SkippedDaysWhenAllDatesLoaded(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC) // 3 дня: 01, 02, 03

	mockClient := mock.NewMockMoexClient(ctrl)
	// НЕ ожидаем вызовов ExportData - все даты уже загружены

	// Передаём уже загруженные даты напрямую
	loadedDates := map[string]bool{
		"2026-04-01": true,
		"2026-04-02": true,
		"2026-04-03": true,
	}

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, loadedDates)

	// Собираем все updates — код отправляет по одному на каждый пропущенный день
	var lastUpdate *ProviderUpdate
	for update := range updateCh {
		lastUpdate = &update
	}

	assert.NotNil(t, lastUpdate)
	assert.NotNil(t, lastUpdate.Progress)
	assert.Equal(t, 3, lastUpdate.Progress.SkippedDays, "All 3 days should be skipped")
	assert.Equal(t, 0, lastUpdate.Progress.RequestsMade, "No requests should be made")
}

// TestGet1MPricesWithProgress_SkippedDaysPartial tests when some dates are already loaded
func TestGet1MPricesWithProgress_SkippedDaysPartial(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC) // 3 дня: 01, 02, 03

	mockClient := mock.NewMockMoexClient(ctrl)

	// Ожидаем только 1 запрос для 03.04 (первые 2 дня уже загружены)
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-03", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// Передаём уже загруженные даты напрямую (только 01 и 02)
	loadedDates := map[string]bool{
		"2026-04-01": true,
		"2026-04-02": true,
	}

	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, loadedDates)

	// Собираем все updates — код отправляет по одному на каждый пропущенный день + одно на загруженный
	var lastUpdate *ProviderUpdate
	for update := range updateCh {
		lastUpdate = &update
	}

	assert.NotNil(t, lastUpdate)
	assert.NotNil(t, lastUpdate.Progress)
	assert.Equal(t, 2, lastUpdate.Progress.SkippedDays, "2 days should be skipped")
	assert.Equal(t, 1, lastUpdate.Progress.RequestsMade, "1 request for day 3")
}

// TestGet1MPricesWithProgress_NoSkippedDaysWhenEmpty tests when no dates are loaded
func TestGet1MPricesWithProgress_NoSkippedDaysWhenEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC) // 2 дня

	mockClient := mock.NewMockMoexClient(ctrl)

	// Ожидаем 2 запроса
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)
	mockClient.EXPECT().
		ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
		Return(&exporter.MoexCandlesResponse{
			Candles: struct{ Data []any }{Data: []any{}},
		}, nil)

	// Передаём nil - будет создана пустая map, никакие дни не будут пропущены
	provider := NewMoexProvider(mockClient, NewConverter())
	updateCh := provider.Get1MPricesWithProgress(context.Background(), "SBER", from, to, exporter.Shares, nil)

	// День 1 - без пропуска
	update := <-updateCh
	assert.NotNil(t, update.Progress)
	assert.Equal(t, 0, update.Progress.SkippedDays, "No days should be skipped")

	// День 2
	update = <-updateCh
	assert.NotNil(t, update.Progress)
	assert.Equal(t, 0, update.Progress.SkippedDays, "No days should be skipped")

	_, ok := <-updateCh
	assert.False(t, ok, "channel should be closed")
}
