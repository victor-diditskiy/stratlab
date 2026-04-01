package collector

import (
	"context"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/parser"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"time"
)

func Collect(ctx context.Context, securityType exporter.SecurityType, ticker string, from, to time.Time, priceChan chan<- []*store.Price1m) error {
	duplicatedPriceMap := make(map[string]*store.Price1m)
	curDate := from
	for curDate.Before(to) {
		offset := 0
		for {
			requestPrices, err := requestPricesWithRetry(securityType, ticker, curDate.Format(time.DateOnly), offset)
			if err != nil {
				return errors.Wrapf(err, "failed to get data for ticker %s in ranges %s and %s", ticker, from.Format(time.DateOnly), to.Format(time.DateOnly))
			}

			if len(requestPrices) == 0 {
				break
			}

			var pricesToSave []*store.Price1m
			for _, requestPrice := range requestPrices {
				datetime := requestPrice.Datetime.Format(time.RFC3339)
				_, ok := duplicatedPriceMap[datetime]
				if ok {
					continue
				}

				duplicatedPriceMap[datetime] = requestPrice
				pricesToSave = append(pricesToSave, requestPrice)
			}

			priceChan <- pricesToSave
			offset += consts.MoexEntriesBatch
		}

		curDate = curDate.Add(24 * time.Hour)
	}

	return nil
}

func requestPricesWithRetry(securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.Price1m, error) {
	var err error

	for i := 0; i < 10; i++ {
		prices, intErr := requestPrices(securityType, ticker, date, offset)
		if intErr != nil {
			if err != nil {
				err = errors.Wrap(intErr, err.Error())
			} else {
				err = intErr
			}

			continue
		}

		return prices, nil
	}

	return nil, errors.Wrap(err, "failed to retry prices request")
}

func requestPrices(securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.Price1m, error) {
	var prices []*store.Price1m

	moexRes, err := exporter.ExportData(securityType, ticker, date, offset)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get data for ticker %s for date %s", ticker, date)
	}

	if len(moexRes.Candles.Data) > 0 {
		for _, datum := range moexRes.Candles.Data {
			price, err := parser.ParseMoexRow(ticker, datum.([]interface{}))
			if err != nil {
				log.Fatal(errors.Wrap(err, "failed to parse data row"))
			}

			prices = append(prices, price)
		}
	}

	return prices, nil
}
