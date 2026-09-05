package client

import (
	"context"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

//go:generate mockgen -destination=mock/latest_candles_provider_mock.go -package=mock -source=$GOFILE

// LatestCandlesProvider — интерфейс получения исторических свечей за последние N дней.
type LatestCandlesProvider interface {
	ForLastDays(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, days int64) ([]*store.PriceCandle, error)
	ForPreviousPeriod(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, from time.Time, to time.Time) ([]*store.PriceCandle, error)
}
