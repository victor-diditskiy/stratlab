package strategy

import (
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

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

// calculateMA — среднее period баров перед последним баром; неполное окно даёт 0.
func calculateMA(history []*store.PriceCandle, period int) float64 {
	if period <= 0 || len(history) <= period {
		return 0
	}

	sum := 0.0
	curIdx := len(history) - 1
	start := curIdx - period
	for i := start; i < curIdx; i++ {
		sum += history[i].Close
	}
	sma := sum / float64(period)

	return sma
}
