package cache

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
)

func TestNewGluedPriceCachePool(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	testGluer := gluer.New()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, testGluer, from, to)

	if pool.ctx != ctx {
		t.Error("context not set correctly")
	}
	if pool.priceCandleStore != mockPriceCandleStore {
		t.Error("priceCandleStore not set correctly")
	}
	if pool.securityStore != mockSecuritiesStore {
		t.Error("securityStore not set correctly")
	}
	if pool.gluer != testGluer {
		t.Error("gluer not set correctly")
	}
	if pool.from != from {
		t.Error("from not set correctly")
	}
	if pool.to != to {
		t.Error("to not set correctly")
	}
	if pool.caches == nil {
		t.Error("caches map should be initialized")
	}
}

func TestGluedPriceCachePool_From(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	pool := NewGluedPriceCachePool(ctx, nil, nil, gluer.New(), from, to)

	if pool.From() != from {
		t.Error("From() should return correct from time")
	}
}

func TestGluedPriceCachePool_To(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	pool := NewGluedPriceCachePool(ctx, nil, nil, gluer.New(), from, to)

	if pool.To() != to {
		t.Error("To() should return correct to time")
	}
}

func TestGluedPriceCachePool_Get_NoSecurities(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock returns empty securities
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{}, nil)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	result, err := pool.Get(ctx, "CNY", from, to)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Error("expected nil result when no securities")
	}
}

func TestGluedPriceCachePool_Get_SecurityStoreError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock returns error
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	result, err := pool.Get(ctx, "CNY", from, to)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Error("result should be nil on error")
	}
}

func TestGluedPriceCachePool_Get_Caching(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock returns empty securities - вызовется только 1 раз
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{}, nil).MaxTimes(1)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	// First call
	result1, err := pool.Get(ctx, "CNY", from, to)
	if err != nil {
		t.Fatalf("first call error: %v", err)
	}

	// Second call - should use cache
	result2, err := pool.Get(ctx, "CNY", from, to)
	if err != nil {
		t.Fatalf("second call error: %v", err)
	}

	// Results should be the same
	if result1 == nil && result2 == nil {
		// OK - both nil
	} else if result1 == nil || result2 == nil {
		t.Error("one result is nil, other is not")
	} else if len(result1) != len(result2) {
		t.Error("cached results should have same length")
	}
}

func TestGluedPriceCachePool_Get_DifferentInstrumentTypes(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Each instrument type should be loaded separately
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{}, nil).MaxTimes(2)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	// Get for CNY
	_, err := pool.Get(ctx, "CNY", from, to)
	if err != nil {
		t.Fatalf("error for CNY: %v", err)
	}

	// Get for RUB
	_, err = pool.Get(ctx, "RUB", from, to)
	if err != nil {
		t.Fatalf("error for RUB: %v", err)
	}

	// Second call for CNY should use cache
	_, err = pool.Get(ctx, "CNY", from, to)
	if err != nil {
		t.Fatalf("error for cached CNY: %v", err)
	}
}

func TestGluedPriceCachePool_Prewarm_EmptyList(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	// Prewarm with empty list should not error
	err := pool.Prewarm(ctx, []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGluedPriceCachePool_Prewarm_MultipleInstrumentTypes(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Each instrument type should be loaded
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{}, nil).Times(3)

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	err := pool.Prewarm(ctx, []string{"CNY", "RUB", "EUR"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGluedPriceCachePool_Prewarm_Error(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock returns error
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	err := pool.Prewarm(ctx, []string{"CNY"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGluedPriceCachePool_Get_Concurrent(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock returns empty securities - должен вызваться 1 раз благодаря кэшированию
	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{}, nil).AnyTimes()

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	var wg sync.WaitGroup
	errChan := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := pool.Get(ctx, "CNY", from, to)
			if err != nil {
				errChan <- err
			}
		}()
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Error(err)
	}
}

func TestGluedPriceCachePool_Get_WithSecuritiesAndPrices(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	// Mock securities
	securities := []*store.Security{
		{
			ID:              1,
			TradeCode:       "CNYH4",
			LastDayOfAppeal: timePtr(time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)),
		},
		{
			ID:              2,
			TradeCode:       "CNYM4",
			LastDayOfAppeal: timePtr(time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)),
		},
	}

	mockSecuritiesStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(securities, nil)

	// Mock prices for each security - возвращаем пустые слайсы
	mockPriceCandleStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{}, nil).AnyTimes()

	pool := NewGluedPriceCachePool(ctx, mockPriceCandleStore, mockSecuritiesStore, gluer.New(), from, to)

	result, err := pool.Get(ctx, "CNY", from, to)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should return empty/nil because no prices found
	if result != nil && len(result) != 0 {
		t.Errorf("expected empty result, got %d prices", len(result))
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}