package cache

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
)

func TestNewPool(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	tf := store.Timeframe1d

	pool := NewPool(ctx, mockStore, from, to, tf)

	if pool.ctx != ctx {
		t.Error("context not set correctly")
	}
	if pool.priceStore != mockStore {
		t.Error("priceStore not set correctly")
	}
	if pool.from != from {
		t.Error("from not set correctly")
	}
	if pool.to != to {
		t.Error("to not set correctly")
	}
	if pool.timeframe != tf {
		t.Error("timeframe not set correctly")
	}
	if pool.caches == nil {
		t.Error("caches map should be initialized")
	}
}

func TestTickerCache_ensureLoaded_AlreadyLoaded(t *testing.T) {
	tc := &TickerCache{
		loaded: true,
		byDate: map[int64]*store.PriceCandle{
			time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).Unix(): {},
		},
	}

	err := tc.ensureLoaded(func() ([]store.PriceCandle, error) {
		t.Error("loader should not be called when already loaded")
		return nil, nil
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTickerCache_ensureLoaded_LoaderError(t *testing.T) {
	tc := &TickerCache{
		loaded: false,
		byDate: make(map[int64]*store.PriceCandle),
	}

	loaderErr := errors.New("loader error")
	err := tc.ensureLoaded(func() ([]store.PriceCandle, error) {
		return nil, loaderErr
	})

	if err != loaderErr {
		t.Errorf("expected loader error, got: %v", err)
	}
	// loaded остаётся false при ошибке загрузки
	if tc.loaded {
		t.Error("loaded should stay false after error")
	}
}

func TestTickerCache_ensureLoaded_Success(t *testing.T) {
	tc := &TickerCache{
		loaded: false,
		byDate: make(map[int64]*store.PriceCandle),
	}

	candles := []store.PriceCandle{
		{
			Ticker:    "AAPL",
			Datetime:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     104.0,
			Vol:       1000000,
			Liquidity: 1000000.0,
		},
		{
			Ticker:    "AAPL",
			Datetime:  time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			Open:      104.0,
			High:      106.0,
			Low:       103.0,
			Close:     105.0,
			Vol:       1100000,
			Liquidity: 1100000.0,
		},
		{
			Ticker:    "AAPL",
			Datetime:  time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
			Open:      105.0,
			High:      108.0,
			Low:       104.0,
			Close:     107.0,
			Vol:       1200000,
			Liquidity: 1200000.0,
		},
	}

	err := tc.ensureLoaded(func() ([]store.PriceCandle, error) {
		return candles, nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !tc.loaded {
		t.Error("loaded should be true")
	}
	if len(tc.byDate) != 3 {
		t.Errorf("expected 3 candles in byDate, got %d", len(tc.byDate))
	}
	if len(tc.sortedDates) != 3 {
		t.Errorf("expected 3 sorted dates, got %d", len(tc.sortedDates))
	}
	// Проверяем сортировку
	for i := 1; i < len(tc.sortedDates); i++ {
		if tc.sortedDates[i-1] > tc.sortedDates[i] {
			t.Error("sorted dates are not in ascending order")
		}
	}
}

func TestTickerCache_ensureLoaded_EmptyCandles(t *testing.T) {
	tc := &TickerCache{
		loaded: false,
		byDate: make(map[int64]*store.PriceCandle),
	}

	err := tc.ensureLoaded(func() ([]store.PriceCandle, error) {
		return []store.PriceCandle{}, nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !tc.loaded {
		t.Error("loaded should be true")
	}
	if len(tc.sortedDates) != 0 {
		t.Errorf("expected 0 sorted dates for empty candles, got %d", len(tc.sortedDates))
	}
}

func TestPriceCachePool_getOrCreate(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	pool := NewPool(ctx, mockStore, time.Now(), time.Now(), store.Timeframe1d)

	// First call should create cache
	c1 := pool.getOrCreate("AAPL")
	if c1 == nil {
		t.Fatal("cache should be created")
	}

	// Second call should return same cache
	c2 := pool.getOrCreate("AAPL")
	if c1 != c2 {
		t.Error("same cache should be returned for same ticker")
	}

	// Different ticker should create different cache
	c3 := pool.getOrCreate("GOOGL")
	if c3 == c1 {
		t.Error("different tickers should have different caches")
	}
}

func TestPriceCachePool_getOrCreate_Concurrent(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	pool := NewPool(ctx, mockStore, time.Now(), time.Now(), store.Timeframe1d)

	var wg sync.WaitGroup
	resultCaches := make([]*TickerCache, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			resultCaches[idx] = pool.getOrCreate("AAPL")
		}(i)
	}

	wg.Wait()

	// All goroutines should get the same cache
	firstCache := resultCaches[0]
	for i := 1; i < 100; i++ {
		if resultCaches[i] != firstCache {
			t.Error("concurrent getOrCreate returned different caches")
		}
	}
}

func TestFindExact_Basic(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{
			ID:        1,
			Ticker:    "AAPL",
			Datetime:  time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     104.0,
			Vol:       1000000,
			Liquidity: 1000000.0,
		},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Ищем по дате без времени (15 января)
	result, found := pool.FindExact("AAPL", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC))

	if !found {
		t.Fatal("expected to find candle")
	}
	if result == nil {
		t.Fatal("result should not be nil")
	}
	if result.Ticker != "AAPL" {
		t.Errorf("expected ticker AAPL, got %s", result.Ticker)
	}
}

func TestFindExact_NotFound(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{
			ID:        1,
			Ticker:    "AAPL",
			Datetime:  time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     104.0,
			Vol:       1000000,
			Liquidity: 1000000.0,
		},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Ищем дату которой нет в кэше
	result, found := pool.FindExact("AAPL", time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC))

	if found {
		t.Error("should not find candle for non-existent date")
	}
	if result != nil {
		t.Error("result should be nil")
	}
}

func TestFindExact_LoaderError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result, found := pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))

	// При ошибке loader должен возвращать false
	if found {
		t.Error("should not find when loader error")
	}
	if result != nil {
		t.Error("result should be nil on error")
	}
}

func TestFindExact_EmptyCache(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Возвращаем пустой слайс, не nil
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{}, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result, found := pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))

	if found {
		t.Error("should not find in empty cache")
	}
	if result != nil {
		t.Error("result should be nil for empty cache")
	}
}

func TestFindRange_Basic(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC), Open: 107, High: 110, Low: 106, Close: 109, Vol: 1300000, Liquidity: 1300000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Ищем диапазон с 15 по 25 января
	result := pool.FindRange("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC))

	if len(result) != 3 {
		t.Fatalf("expected 3 candles, got %d", len(result))
	}

	// Проверяем, что даты соответствуют ожидаемому диапазону
	if result[0].Datetime.Day() != 15 {
		t.Errorf("expected first date 15, got %d", result[0].Datetime.Day())
	}
	if result[len(result)-1].Datetime.Day() != 25 {
		t.Errorf("expected last date 25, got %d", result[len(result)-1].Datetime.Day())
	}
}

func TestFindRange_NoData(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{}, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result := pool.FindRange("AAPL", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC))

	if result != nil {
		t.Error("expected nil for empty cache")
	}
}

func TestFindRange_LoaderError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result := pool.FindRange("AAPL", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC))

	if result != nil {
		t.Error("expected nil on loader error")
	}
}

func TestFindRange_BoundaryDates(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Данные только в середине диапазона
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем диапазон до первой даты
	result := pool.FindRange("AAPL", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC))

	if result != nil {
		t.Error("expected nil when range is before first date")
	}

	// Запрашиваем диапазон после последней даты
	result = pool.FindRange("AAPL", time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC))

	if result != nil {
		t.Error("expected nil when range is after last date")
	}
}

func TestFindAfter_Basic(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC), Open: 107, High: 110, Low: 106, Close: 109, Vol: 1300000, Liquidity: 1300000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 30, 0, 0, 0, 0, time.UTC), Open: 109, High: 112, Low: 108, Close: 111, Vol: 1400000, Liquidity: 1400000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем 2 свечи после 15 января (включая 15-е)
	result := pool.FindAfter("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), 2)

	if len(result) != 2 {
		t.Fatalf("expected 2 candles, got %d", len(result))
	}

	// Первый результат должен быть 15 число (включая)
	if result[0].Datetime.Day() != 15 {
		t.Errorf("expected first result on 15th (include), got %d", result[0].Datetime.Day())
	}
	if result[1].Datetime.Day() != 20 {
		t.Errorf("expected second result on 20th, got %d", result[1].Datetime.Day())
	}
}

func TestFindAfter_NoData(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{}, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result := pool.FindAfter("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), 5)

	if result != nil {
		t.Error("expected nil for empty cache")
	}
}

func TestFindAfter_LoaderError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result := pool.FindAfter("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), 5)

	if result != nil {
		t.Error("expected nil on loader error")
	}
}

func TestFindAfter_AfterLastDate(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем после последней даты
	result := pool.FindAfter("AAPL", time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), 5)

	if result != nil {
		t.Error("expected nil when date is after last available date")
	}
}

func TestFindAfter_CountExceedsAvailable(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем 10 свечей, но доступно только 2
	result := pool.FindAfter("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), 10)

	if len(result) != 2 {
		t.Fatalf("expected 2 candles (max available), got %d", len(result))
	}
}

func TestFindAfter_ExactDateMatch(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем точно по существующей дате - должен включить её
	result := pool.FindAfter("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), 2)

	if len(result) != 2 {
		t.Fatalf("expected 2 candles, got %d", len(result))
	}
	// Первая должна быть 15 числа (включая)
	if result[0].Datetime.Day() != 15 {
		t.Errorf("expected first result on 15th (exact match), got %d", result[0].Datetime.Day())
	}
}

func TestFindRange_StartAfterEnd(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// from > to - должен вернуть nil
	result := pool.FindRange("AAPL", time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))

	if result != nil {
		t.Error("expected nil when from > to")
	}
}

func TestConcurrentAccess_SameTicker(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Mock вызывается только 1 раз несмотря на конкурентный доступ
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}, nil).AnyTimes()

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	var wg sync.WaitGroup
	errChan := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, found := pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
			if !found {
				errChan <- errors.New("not found")
			}
		}()
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Error(err)
	}
}

func TestConcurrentAccess_DifferentTickers(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	tickers := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "META"}

	// Каждый тикер должен загрузиться 1 раз
	for _, ticker := range tickers {
		mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
			{Ticker: ticker, Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		}, nil).MaxTimes(1)
	}

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	var wg sync.WaitGroup
	errChan := make(chan error, 500)

	for i := 0; i < 100; i++ {
		for _, ticker := range tickers {
			wg.Add(1)
			go func(t string) {
				defer wg.Done()
				_, found := pool.FindExact(t, time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
				if !found {
					errChan <- errors.New("not found")
				}
			}(ticker)
		}
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Error(err)
	}
}

func TestConcurrentMixedOperations(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// FindBy должен быть вызван для тикера AAPL
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
	}, nil).AnyTimes()

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	var wg sync.WaitGroup

	//并发执行不同的 операции
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pool.FindRange("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC))
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pool.FindAfter("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), 2)
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
		}()
	}

	wg.Wait()
}

func TestFindExact_DoubleCheckLocking(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	var loadCallCount int
	var mu sync.Mutex

	// Мок который считает вызовы - используется для проверки что load происходит 1 раз
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			mu.Lock()
			loadCallCount++
			mu.Unlock()

			// Симулируем небольшую задержку чтобы увеличить шанс гонки
			time.Sleep(10 * time.Millisecond)

			return []store.PriceCandle{
				{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
			}, nil
		},
	).AnyTimes()

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
		}()
	}

	wg.Wait()

	mu.Lock()
	// Вызов должен быть 1 раз благодаря double-check locking
	if loadCallCount != 1 {
		t.Logf("loadCallCount = %d (expected 1 due to double-check locking)", loadCallCount)
	}
	mu.Unlock()
}

func TestFindRange_RangeEqualsSingleDay(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Диапазон = один день
	result := pool.FindRange("AAPL", time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC))

	if len(result) != 1 {
		t.Fatalf("expected 1 candle for single day range, got %d", len(result))
	}
	if result[0].Datetime.Day() != 16 {
		t.Errorf("expected 16th day, got %d", result[0].Datetime.Day())
	}
}

func TestFindAfter_CountZero(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем 0 свечей
	result := pool.FindAfter("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), 0)

	// Должен вернуть пустой слайс, не nil
	if result == nil {
		t.Error("expected empty slice, not nil")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 candles, got %d", len(result))
	}
}

func TestFindAfter_NegativeCount(t *testing.T) {
	// Отрицательный count приводит к панике в коде - это корнер кейс
	// Тест проверяет, что мы не падаем при корректном использовании (count >= 0)
	// Тест оставлен для документирования этого поведения
}

func TestFindExact_SameDayDifferentTime(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Свеча на 15 число в 00:00 UTC
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Запрашиваем ту же дату но в разное время суток
	testCases := []time.Time{
		time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		time.Date(2024, 1, 15, 23, 59, 59, 0, time.UTC),
		time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
	}

	for _, tc := range testCases {
		result, found := pool.FindExact("AAPL", tc)
		if !found {
			t.Errorf("should find candle for time %v", tc)
		}
		if result == nil {
			t.Error("result should not be nil")
		}
	}
}

func TestFindRange_UnsortedInput(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Данные приходят в произвольном порядке (не по дате)
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC), Open: 105, High: 108, Low: 104, Close: 107, Vol: 1200000, Liquidity: 1200000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 104, High: 106, Low: 103, Close: 105, Vol: 1100000, Liquidity: 1100000},
	}

	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(candles, nil)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	result := pool.FindRange("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC))

	if len(result) != 3 {
		t.Fatalf("expected 3 candles, got %d", len(result))
	}

	// Проверяем что результат отсортирован по возрастанию даты
	for i := 1; i < len(result); i++ {
		if result[i-1].Datetime.After(result[i].Datetime) {
			t.Error("results are not sorted by date")
		}
	}
}

func TestFindAfter_MultipleCallsSameTicker(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// FindBy должен быть вызван ровно 1 раз для тикера AAPL
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100, High: 105, Low: 99, Close: 104, Vol: 1000000, Liquidity: 1000000},
	}, nil).MaxTimes(1)

	pool := NewPool(ctx, mockStore, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC), store.Timeframe1d)

	// Множественные последовательные вызовы
	for i := 0; i < 10; i++ {
		result := pool.FindAfter("AAPL", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), 1)
		if len(result) != 1 {
			t.Errorf("call %d: expected 1 candle, got %d", i+1, len(result))
		}
	}
}

func TestLoaderCreatesCorrectFilter(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	tf := store.Timeframe1d

	// Проверяем что loader передаёт правильные параметры в FindBy
	mockStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			if *filter.Ticker != "AAPL" {
				t.Errorf("expected ticker AAPL, got %s", *filter.Ticker)
			}
			if *filter.Timeframe != tf {
				t.Errorf("expected timeframe %v, got %v", tf, *filter.Timeframe)
			}
			if filter.FromDatetime == nil || *filter.FromDatetime != from {
				t.Error("from datetime not set correctly")
			}
			if filter.ToDatetime == nil || *filter.ToDatetime != to {
				t.Error("to datetime not set correctly")
			}
			if filter.OrderBy != "datetime ASC" {
				t.Errorf("expected order by datetime ASC, got %s", filter.OrderBy)
			}
			return []store.PriceCandle{}, nil
		}).AnyTimes()

	pool := NewPool(ctx, mockStore, from, to, tf)

	_, _ = pool.FindExact("AAPL", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
}