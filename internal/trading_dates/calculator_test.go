package trading_dates

import (
	"context"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// AC-HAPPY.1: Добавление торговых дат из price_candles
func TestCalculate_AddsNewDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Подготовка моков
	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Даты из price_candles
	candleDates := []time.Time{
		time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
	}

	// Существующие даты в БД
	existingDates := &store.TradingDates{
		DatesList: []time.Time{time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)},
		DatesMap:  map[time.Time]struct{}{time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC): {}},
	}

	// Ожидаемые вызовы
	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(existingDates, nil)
	mockTradingStore.EXPECT().AddTradingDates(ctx, gomock.Any()).Return(nil)

	// Создаём Calculator с моками
	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	// Выполняем
	err := calc.Calculate(ctx)

	// Проверяем
	assert.NoError(t, err)
}

// AC-HAPPY.3: Idempotency - повторный вызов не создаёт дубликаты
func TestCalculate_NoDuplicatesOnRepeatedCall(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Те же даты из price_candles
	candleDates := []time.Time{
		time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC),
	}

	// Даты уже существуют в БД
	existingDates := &store.TradingDates{
		DatesList: []time.Time{
			time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC),
		},
		DatesMap: map[time.Time]struct{}{
			time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC): {},
			time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC): {},
		},
	}

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(existingDates, nil)
	// AddTradingDates не должен быть вызван, т.к. все даты уже существуют

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.NoError(t, err)
}

// AC-EDGE.1: Пустая таблица price_candles
func TestCalculate_EmptyPriceCandles(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Пустой результат из price_candles
	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return([]time.Time{}, nil)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.NoError(t, err)
}

// AC-EDGE.2: Пустая таблица trading_dates (первый запуск)
func TestCalculate_EmptyTradingDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	candleDates := []time.Time{
		time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC),
	}

	// Пустая таблица trading_dates
	existingDates := &store.TradingDates{
		DatesList: []time.Time{},
		DatesMap:  map[time.Time]struct{}{},
	}

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(existingDates, nil)
	mockTradingStore.EXPECT().AddTradingDates(ctx, gomock.Any()).Return(nil)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.NoError(t, err)
}

// AC-EDGE.3: Одна дата с множеством свечей (DUPLICATE в SQL ответит уникальными датами)
func TestCalculate_OneDateWithManyCandles(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Только одна уникальная дата (несмотря на множество свечей)
	candleDates := []time.Time{
		time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC),
	}

	existingDates := &store.TradingDates{
		DatesList: []time.Time{},
		DatesMap:  map[time.Time]struct{}{},
	}

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(existingDates, nil)
	mockTradingStore.EXPECT().AddTradingDates(ctx, gomock.Any()).Return(nil)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.NoError(t, err)
}

// Тест ошибки при получении дат из price_candles
func TestCalculate_ErrorGettingCandleDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(nil, assert.AnError)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get dates from price candles")
}

// Тест ошибки при получении существующих дат
func TestCalculate_ErrorGettingExistingDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	candleDates := []time.Time{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(nil, assert.AnError)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get existing trading dates")
}

// Тест ошибки при добавлении дат
func TestCalculate_ErrorAddingDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceReader := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	candleDates := []time.Time{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}
	existingDates := &store.TradingDates{
		DatesList: []time.Time{},
		DatesMap:  map[time.Time]struct{}{},
	}

	mockPriceReader.EXPECT().GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d).Return(candleDates, nil)
	mockTradingStore.EXPECT().GetTradingDates(ctx).Return(existingDates, nil)
	mockTradingStore.EXPECT().AddTradingDates(ctx, gomock.Any()).Return(assert.AnError)

	calc := NewCalculatorWithInterfaces(mockPriceReader, mockTradingStore)

	err := calc.Calculate(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add new trading dates")
}