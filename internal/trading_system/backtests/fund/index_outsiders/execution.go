package index_outsiders

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

const (
	compareInterval = 60
)

// Execute выполняет торговую систему. Бизнес-логика будет добавлена позже.
func (fts *FundIndexOutsidersTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	from, to := fts.config.DateFrom, fts.config.DateTo
	indexPrices, err := fts.getPrices(ctx, "IMOEX", from, to)
	if err != nil {
		return nil, "", errors.Wrap(err, "failed to get prices")
	}

	outsiderPrices := make(map[string][]store.PriceCandle)
	for outsider := range outsiders {
		prices, err := fts.getPrices(ctx, outsider, from, to)
		if err != nil {
			return nil, "", errors.Wrap(err, "failed to get prices")
		}

		outsiderPrices[outsider] = prices
	}

	for i, indexPrice := range indexPrices {
		if i <= compareInterval {
			continue
		}

		curPrice := indexPrice
		comparePrice := indexPrices[i-60]

		for _, candles := range outsiderPrices {
			_ = candles
		}
		diff := (curPrice.Close - comparePrice.Close) / comparePrice.Close
		println(fmt.Sprintf("%s %.2f", curPrice.Date, diff))
	}

	println(indexPrices)
	return nil, "", fmt.Errorf("FundIndexOutsidersTS: Execute() not implemented yet")
}

func (fts *FundIndexOutsidersTS) getPrices(ctx context.Context, ticker string, from, to *time.Time) ([]store.PriceCandle, error) {
	prices, err := fts.priceStore.FindBy(ctx, store.PriceCandleFilter{
		Ticker:    &ticker,
		Timeframe: lo.ToPtr(store.Timeframe1m),
		FromDate:  from,
		ToDate:    to,
		OrderBy:   "date ASC",
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to find prices")
	}

	return prices, nil
}
