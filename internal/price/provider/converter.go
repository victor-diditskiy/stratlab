package provider

import (
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/parser"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/pkg/errors"
)

// Converter конвертирует данные от MOEX в структуру PriceCandle
type Converter struct{}

// NewConverter создаёт новый конвертер
func NewConverter() *Converter {
	return &Converter{}
}

// Convert преобразует MoexCandlesResponse в срез PriceCandle
func (c *Converter) Convert(moexRes *exporter.MoexCandlesResponse, ticker string) ([]*store.PriceCandle, error) {
	if moexRes == nil || len(moexRes.Candles.Data) == 0 {
		return []*store.PriceCandle{}, nil
	}

	var candles []*store.PriceCandle

	for _, datum := range moexRes.Candles.Data {
		row, ok := datum.([]interface{})
		if !ok || len(row) < 8 {
			continue
		}

		price1m, err := parser.ParseMoexRow(ticker, row)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse moex row")
		}
		if price1m == nil {
			continue
		}

		candle := &store.PriceCandle{
			Ticker:    ticker,
			Datetime:  price1m.Datetime,
			Date:      price1m.Datetime.Format(time.DateOnly),
			Open:      price1m.Open,
			High:      price1m.High,
			Low:       price1m.Low,
			Close:     price1m.Close,
			Vol:       price1m.Vol,
			Liquidity: price1m.Liquidity,
			Timeframe: store.Timeframe1m,
		}
		candles = append(candles, candle)
	}

	return candles, nil
}

// FilterDuplicates удаляет дубликаты по полю Datetime
func FilterDuplicates(candles []*store.PriceCandle) []*store.PriceCandle {
	if len(candles) == 0 {
		return candles
	}

	seen := make(map[time.Time]bool)
	result := make([]*store.PriceCandle, 0, len(candles))

	for _, c := range candles {
		if !seen[c.Datetime] {
			seen[c.Datetime] = true
			result = append(result, c)
		}
	}

	return result
}

// SortByDatetime сортирует срезы по полю Datetime по возрастанию
func SortByDatetime(candles []*store.PriceCandle) {
	sort.Slice(candles, func(i, j int) bool {
		return candles[i].Datetime.Before(candles[j].Datetime)
	})
}