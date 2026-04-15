package provider

import (
	"context"
	"log"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const maxRetries = 10

var (
	ErrEmptyTicker      = errors.New("ticker is required")
	ErrInvalidDateRange = errors.New("from must be before to")
)

// moexProvider 提供 MOEX 1分钟价格数据
type moexProvider struct {
	client    exporter.MoexClient
	converter *Converter
}

// NewMoexProvider создает новый провайдер с явной передачей клиента и конвертера
func NewMoexProvider(client exporter.MoexClient, converter *Converter) *moexProvider {
	return &moexProvider{
		client:    client,
		converter: converter,
	}
}

// Get1MPrices получает 1-минутные цены с MOEX для заданного тикера и диапазона дат.
// Возвращает срез PriceCandle с Timeframe=1m, отсортированный по Datetime.
func (p *moexProvider) Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error) {
	if err := validateInput(ticker, from, to); err != nil {
		return nil, err
	}

	var allCandles []*store.PriceCandle

	// Цикл по каждому дню в диапазоне
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		date := d.Format(time.DateOnly)
		offset := 0

		for {
			candles, err := p.requestPricesWithRetry(ctx, securityType, ticker, date, offset)
			if err != nil {
				return nil, err
			}

			if len(candles) == 0 {
				break
			}

			allCandles = append(allCandles, candles...)
			offset += consts.MoexEntriesBatch
		}
	}

	// Фильтрация дубликатов
	allCandles = FilterDuplicates(allCandles)

	// Сортировка по Datetime
	SortByDatetime(allCandles)

	return allCandles, nil
}

func (p *moexProvider) requestPricesWithRetry(ctx context.Context, securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.PriceCandle, error) {
	var err error

	for i := 0; i < maxRetries; i++ {
		candles, intErr := p.requestPrices(securityType, ticker, date, offset)
		if intErr != nil {
			if err != nil {
				err = errors.Wrap(intErr, err.Error())
			} else {
				err = intErr
			}
			log.Printf("Retry %d/%d for %s: %v", i+1, maxRetries, ticker, err)
			continue
		}

		return candles, nil
	}

	return nil, errors.Wrap(err, "failed to retry prices request")
}

func (p *moexProvider) requestPrices(securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.PriceCandle, error) {
	moexRes, err := p.client.ExportData(securityType, ticker, date, offset)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get data for ticker %s for date %s", ticker, date)
	}

	candles, err := p.converter.Convert(moexRes, ticker)
	if err != nil {
		return nil, errors.Wrap(err, "failed to convert moex response")
	}

	return candles, nil
}

func validateInput(ticker string, from, to time.Time) error {
	if ticker == "" {
		return ErrEmptyTicker
	}
	if !from.Before(to) {
		return ErrInvalidDateRange
	}
	return nil
}
