package provider

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"

	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// latestCandlesProvider — провайдер для получения последних свечей
type latestCandlesProvider struct {
	adapter *RealClientAdapter
}

// NewLatestCandlesProvider — создает новый провайдер свечей
func NewLatestCandlesProvider(adapter *RealClientAdapter) finamclient.LatestCandlesProvider {
	return &latestCandlesProvider{
		adapter: adapter,
	}
}

// ForLastDays — возвращает свечи за последние N дней для указанного тикера и таймфрейма
func (p *latestCandlesProvider) ForLastDays(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, days int64) ([]*store.PriceCandle, error) {
	if days <= 0 {
		return []*store.PriceCandle{}, nil
	}

	// Валидация: если ticker уже содержит @MISX, используем как есть
	if !strings.Contains(symbol, "@") {
		return nil, fmt.Errorf("symbol должен содержать MISX или RTSX")
	}

	now := time.Now().Add(15 * time.Minute)
	start := now.AddDate(0, 0, -int(days))
	//start := now.Add(-20 * time.Minute)
	println(now.Format(time.RFC3339))

	return p.adapter.GetHistoryBars(ctx, symbol, timeframe, start, now, 0)
}

// ForPreviousPeriod — возвращает свечи за указанных период для указанного тикера и таймфрейма
func (p *latestCandlesProvider) ForPreviousPeriod(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, from time.Time, to time.Time) ([]*store.PriceCandle, error) {
	// Валидация: если ticker уже содержит @MISX, используем как есть
	if !strings.Contains(symbol, "@") {
		return nil, fmt.Errorf("symbol должен содержать MISX или RTSX")
	}

	//start := now.Add(-20 * time.Minute)

	return p.adapter.GetHistoryBars(ctx, symbol, timeframe, from, to, 0)
}
