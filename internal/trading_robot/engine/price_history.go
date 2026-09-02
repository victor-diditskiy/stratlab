package engine

import (
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"time"
)

type PriceHistory struct {
	Slice []*store.PriceCandle
	Map   map[string]*store.PriceCandle
}

func hasPriceInHistory(priceHistory *PriceHistory, price *store.PriceCandle) bool {
	_, ok := priceHistory.Map[price.Datetime.Format(time.RFC3339)]
	return ok
}

func addPriceToHistory(priceHistory *PriceHistory, price *store.PriceCandle) {
	_, ok := priceHistory.Map[price.Datetime.Format(time.RFC3339)]
	if ok {
		return
	}

	locPriceCandle := *price
	priceHistory.Map[price.Datetime.Format(time.RFC3339)] = &locPriceCandle
	priceHistory.Slice = append(priceHistory.Slice, &locPriceCandle)

	//log.Printf("[FilteredTrendV1] Обновлена история: %d", len(priceHistory.Slice))
}
