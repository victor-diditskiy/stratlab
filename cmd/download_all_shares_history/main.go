package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"time"
)

var (
	fromDate = "2025-01-01T00:00:00Z"
	toDate   = "2025-07-31T23:59:59Z"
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

	shares, err := securitiesStore.GetShares(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, share := range shares {
		dataset, err := collector.CollectV2(share.TradeCode, from, to)
		if err != nil {
			if errors.Is(err, exporter.UndefinedTicker) {
				println(fmt.Sprintf("%s: undefined ticker", share.TradeCode))
				continue
			}
			panic(errors.Wrapf(err, "failed to collect by ticker %s", share.TradeCode))
		}

		price, err := rawPriceStore.GetLatestPriceBeforeDate(ctx, share.TradeCode, to)
		if err != nil {
			log.Fatal(err)
		}

		var updatedPrices int64
		for _, finamRow := range dataset {
			if price != nil {
				if price.Ticker == finamRow.Ticker && (finamRow.Datetime.Before(price.Datetime) || finamRow.Datetime.Equal(price.Datetime)) {
					continue
				}
			}

			updatedPrices++
			err = rawPriceStore.SavePrice(ctx, finamRow)
			if err != nil {
				log.Fatal(err)
			}
		}

		println(fmt.Sprintf("%s: %d prices updated", share.TradeCode, updatedPrices))
	}

	println("Done!")
}
