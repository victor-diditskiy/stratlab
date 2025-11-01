package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"time"
)

var (
	fromDate = "2025-08-01T00:00:00Z"
	toDate   = "2025-09-09T00:00:00Z"
	ticker   = "LKOH"
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	rawPriceStore := store.NewRawPrice(db)

	from, err := time.Parse(time.RFC3339, fromDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse from date"))
	}

	to, err := time.Parse(time.RFC3339, toDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse to date"))
	}

	dataset, err := collector.CollectV2(ticker, from, to)
	if err != nil {
		panic(errors.Wrapf(err, "failed to collect by ticker %s", ticker))
	}

	price, err := rawPriceStore.GetLatestPriceBeforeDate(ctx, ticker, time.Now())
	if err != nil {
		log.Fatal(err)
	}

	for _, finamRow := range dataset {
		if price != nil {
			if price.Ticker == finamRow.Ticker && (finamRow.Datetime.Before(price.Datetime) || finamRow.Datetime.Equal(price.Datetime)) {
				continue
			}
		}

		err = rawPriceStore.SaveFinamPriceToPrice1m(ctx, finamRow)
		if err != nil {
			log.Fatal(err)
		}
	}
}
