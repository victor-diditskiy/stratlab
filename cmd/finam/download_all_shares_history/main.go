package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/finam"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/downloader"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"sync"
	"time"
)

var (
	fromDate  = "2026-04-01T00:00:00+03:00"
	toDate    = "2026-04-23T23:59:59+03:00"
	batchSize = 1000
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	securitiesStore := store.NewSecurities(db)
	rawPriceStore := store.NewRawPrice(db)

	from, err := time.Parse(time.RFC3339, fromDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse from date"))
	}

	to, err := time.Parse(time.RFC3339, toDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse to date"))
	}

	shares, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Fatal(err)
	}

	wg := sync.WaitGroup{}
	wg.Add(len(shares))
	for _, share := range shares {
		println(fmt.Sprintf("%s: start handling", share.TradeCode))
		go func(share *store.Security) {
			defer wg.Done()

			// Collect prices
			dataset, err := collector.CollectV2(share.TradeCode, from, to)
			if err != nil {
				if errors.Is(err, downloader.UndefinedTicker) {
					println(fmt.Sprintf("%s: undefined ticker", share.TradeCode))
					return
				}
				panic(errors.Wrapf(err, "failed to collect by ticker %s", share.TradeCode))
			}

			price, err := rawPriceStore.GetLatestPriceBeforeDate(ctx, share.TradeCode, to)
			if err != nil {
				log.Fatal(err)
			}

			var updatedPrices int64
			price1mBatches := [][]*finam.ExportRow{}
			batchInc := 0
			var batch []*finam.ExportRow
			for i, finamRow := range dataset {
				if price != nil {
					if price.Ticker == finamRow.Ticker && (finamRow.Datetime.Before(price.Datetime) || finamRow.Datetime.Equal(price.Datetime)) {
						continue
					}
				}
				batchInc++

				batch = append(batch, finamRow)

				if len(dataset) == i || batchInc == batchSize {
					price1mBatches = append(price1mBatches, batch)
					batchInc = 0
					batch = []*finam.ExportRow{}
				}

				updatedPrices++
			}

			if len(batch) != 0 {
				price1mBatches = append(price1mBatches, batch)
			}

			// Save 1m prices by batches
			for _, price1mBatch := range price1mBatches {
				err = rawPriceStore.SaveFinamToPrices1m(ctx, price1mBatch)
				if err != nil {
					log.Fatal(errors.Wrap(err, "failed to save batch of 1m prices"))
				}
			}

			// Calculate and save daily prices
			//var dailyPricesBatch []*store.Price1m
			for i, finamRow := range dataset {

				if len(dataset) == i+1 || (i+1 < len(dataset) && dataset[i+1].Datetime.Day() != dataset[i].Datetime.Day()) {
					var dailyPrice *store.Price1m
					dailyPrice, err = rawPriceStore.CalculateDailyPrice(ctx, share.TradeCode, finamRow.Datetime)
					if err != nil {
						log.Fatal(errors.Wrap(err, "failed to calculate daily price"))
					}

					err = rawPriceStore.SaveDailyPrice(ctx, dailyPrice)
					if err != nil {
						log.Fatal(errors.Wrap(err, "failed to save daily prices"))
					}
				}
			}

			/**
			err = rawPriceStore.SaveDailyPrices(ctx, dailyPricesBatch)
			if err != nil {
				log.Fatal(errors.Wrap(err, "failed to save daily prices"))
			}
			*/

			println(fmt.Sprintf("%s: %d prices updated", share.TradeCode, updatedPrices))
		}(share)
	}

	wg.Wait()

	err = securitiesStore.RefreshViews(ctx, "daily_prices")
	if err != nil {
		log.Fatal(err)
	}
	err = securitiesStore.RefreshViews(ctx, "prices_sma")
	if err != nil {
		log.Fatal(err)
	}
	err = securitiesStore.RefreshViews(ctx, "shares_daily_median_value")
	if err != nil {
		log.Fatal(err)
	}
	err = securitiesStore.RefreshViews(ctx, "momentum")
	if err != nil {
		log.Fatal(err)
	}

	println("Done!")
}
