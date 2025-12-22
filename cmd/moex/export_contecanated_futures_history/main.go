package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	finamExporter "github.com/victor-diditskiy/finam-downloader/internal/finam/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"sort"
	"time"
)

const (
	futuresHistoryPeriod = 24 * 203 * time.Hour
	rawStartDate         = "2025-07-01"
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	rawPriceStore := store.NewRawPrice(db)
	securitiesStore := store.NewSecurities(db)

	exporter := finamExporter.NewExporter()

	futures, err := securitiesStore.GetSecurities(ctx, "Фьючерсы")
	if err != nil {
		log.Fatal(err)
	}

	sort.Slice(futures, func(i, j int) bool {
		if futures[i] == nil {
			return false
		}

		if futures[j] == nil {
			return false
		}

		return futures[i].LastDayOfAppeal.Before(*futures[j].LastDayOfAppeal)
	})

	var from, to *time.Time
	tmpDate, err := time.Parse(time.DateOnly, rawStartDate)
	if err != nil {
		log.Fatal(err)
	}
	from = &tmpDate

	var history []*store.Price
	var startDate *time.Time
	for _, future := range futures {
		if startDate == nil {
			date := future.LastDayOfAppeal.Add(-90 * 24 * time.Hour)
			startDate = &date

			if from == nil {
				from = &date
			}
		}

		prices, err := rawPriceStore.GetPrices(ctx, future.TradeCode)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "failed to get prices for %s", future.TradeCode))
		}

		for _, price := range prices {
			if price.Datetime.Before(*from) || price.Datetime.Before(*startDate) {
				continue
			}

			// Ставим окно в 2 дня между последней датой обращения фьюча и новым фьючом
			if price.Datetime.After(future.LastDayOfAppeal.Add(2 * 24 * time.Hour)) {
				continue
			}

			history = append(history, price)
		}

		startDate = future.LastDayOfAppeal
	}

	println("Start writing to file")

	to = &history[len(history)-1].Datetime
	filename := fmt.Sprintf("CNY-%s-%s", from.Format(time.DateOnly), to.Format(time.DateOnly))
	err = exporter.ExportToFile(
		ctx,
		"CNY",
		history,
		filename,
	)
	if err != nil {
		log.Fatal(err)
	}

	println("DONE!", len(futures))
}
