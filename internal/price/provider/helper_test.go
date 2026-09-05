package provider

import (
	"context"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// ============================================================
// ТЕСТОВЫЙ ПОДПИСЧИК
// ============================================================

type TestSubscriber struct {
	ReceivedBars []*store.PriceCandle
	mu           sync.Mutex
	done         chan struct{}
}

func NewTestSubscriber() *TestSubscriber {
	return &TestSubscriber{
		ReceivedBars: make([]*store.PriceCandle, 0),
		done:         make(chan struct{}),
	}
}

func (s *TestSubscriber) SendPrice(ctx context.Context, price *store.PriceCandle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ReceivedBars = append(s.ReceivedBars, price)
	select {
	case s.done <- struct{}{}:
	default:
	}
}

func (s *TestSubscriber) WaitForBars(count int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for len(s.GetBars()) < count {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func (s *TestSubscriber) GetBars() []*store.PriceCandle {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ReceivedBars
}

// ============================================================
// ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ
// ============================================================

// createTestCandle формирует тестовую свечу с ТИКЕРОМ (иначе защитная сверка
// candle.Ticker == stream.ticker в dispatchBar отбросила бы её как «чужую»).
// Тикер нормализуется из symbol так же, как в продакшн-адapter.newPriceCandle.
func createTestCandle(symbol string, open, high, low, close float64, volume int64) *store.PriceCandle {
	return &store.PriceCandle{
		Ticker:    normalizeTicker(symbol),
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Vol:       volume,
		Liquidity: close * float64(volume),
	}
}
