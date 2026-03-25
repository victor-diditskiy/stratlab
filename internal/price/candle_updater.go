package price

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"time"
)

type PriceUpdater struct {
	rawPrice1mStore *store.RawPrice1MStore
}

func NewPriceUpdater(rawPrice1mStore *store.RawPrice1MStore) *PriceUpdater {
	return &PriceUpdater{
		rawPrice1mStore: rawPrice1mStore,
	}
}

func (p *PriceUpdater) UpdatePriceCandles(ctx context.Context, ticker string, pricesToUpdate []*store.Price) error {
	var updatedPrices []*store.Price

	var singleDate *time.Time
	var candleNum int32
	for _, price := range pricesToUpdate {
		if singleDate == nil {
			t := price.Datetime
			singleDate = &t
		}

		if !(singleDate.Day() == price.Datetime.Day() &&
			singleDate.Month() == price.Datetime.Month() &&
			singleDate.Year() == price.Datetime.Year()) {
			t := price.Datetime
			singleDate = &t

			candleNum = 0
		}

		candleNum++

		// Значит номер свечи уже обновлен
		if price.CandleNum != -1 {
			continue
		}

		price.CandleNum = candleNum

		updatedPrices = append(updatedPrices, price)
	}

	if len(updatedPrices) == 0 {
		println(fmt.Sprintf("no price candles num to update for ticker %s", ticker))
		return nil
	}

	err := p.rawPrice1mStore.UpdatePriceCandles(ctx, updatedPrices)
	if err != nil {
		return errors.Wrap(err, "failed to update price_candle")
	}
	return nil
}
