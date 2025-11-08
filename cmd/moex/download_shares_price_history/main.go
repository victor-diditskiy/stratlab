package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"sync"
	"time"
)

const (
	fromDate = "2025-10-25T00:00:00+03:00"
	toDate   = "2025-11-01T23:59:59+03:00"
)

func main() {
	ctx := context.Background()
	from, err := time.Parse(time.RFC3339, fromDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse from date"))
	}

	to, err := time.Parse(time.RFC3339, toDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse to date"))
	}

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	tradingDateStore := store.NewTradingDateStore(db)
	rawPriceStore := store.NewRawPrice(db)
	securitiesStore := store.NewSecurities(db)

	//tradingDatesChan := make(chan time.Time)
	tradingDatesContainer, err := tradingDateStore.GetTradingDates(ctx)
	if err != nil {
		log.Fatal(errors.Wrapf(err, "failed to get trading_dates"))
	}
	println(len(tradingDatesContainer.DatesList))

	shares, err := securitiesStore.GetShares(ctx)
	if err != nil {
		log.Fatal(err)
	}

	storePriceChan := make(chan []*store.Price)

	go func() {
		for prices := range storePriceChan {
			err = rawPriceStore.SavePrices1m(ctx, prices)
			if err != nil {
				log.Fatal(errors.Wrap(err, "failed to save batch of 1m prices"))
			}
		}

		println("done listening chan")
	}()

	wg := sync.WaitGroup{}
	wg.Add(len(shares))
	for _, share := range shares {
		go func(ticker string) {
			defer wg.Done()
			println(fmt.Sprintf("%s start collecting prices", ticker))

			err = collector.Collect(ctx, ticker, from, to, storePriceChan)
			if err != nil {
				log.Fatal(errors.Wrapf(err, "failed to collect prices for ticker %s", ticker))
			}

			println(fmt.Sprintf("%s collecting finished", ticker))
		}(share.TradeCode)
	}

	wg.Wait()
	close(storePriceChan)
	println("Prices downloaded")

	println("Start updating views")
	err = securitiesStore.RefreshViews(ctx, "daily_prices")
	if err != nil {
		log.Fatal(err)
	}
	println("daily_prices updated!")

	err = securitiesStore.RefreshViews(ctx, "prices_sma")
	if err != nil {
		log.Fatal(err)
	}
	println("prices_sma updated!")

	err = securitiesStore.RefreshViews(ctx, "shares_median_liquidity")
	if err != nil {
		log.Fatal(err)
	}
	println("shares_median_liquidity updated!")

	err = securitiesStore.RefreshViews(ctx, "momentum")
	if err != nil {
		log.Fatal(err)
	}
	println("momentum updated!")

	println("done!")
}
