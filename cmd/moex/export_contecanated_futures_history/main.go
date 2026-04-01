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
	rawStartDate         = "2020-01-01"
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

	futuresHistory := map[string][]*store.Price1m{}
	futuresDate := map[string]struct {
		From, StartDate, To *time.Time
	}{}
	for _, future := range futures {
		_, ok := futuresDate[future.InstrumentType]
		if !ok {
			futuresDate[future.InstrumentType] = struct {
				From, StartDate, To *time.Time
			}{
				From: from,
			}
		}
	}

	for _, future := range futures {
		futureDate, ok := futuresDate[future.InstrumentType]
		if !ok {
			log.Fatal(errors.Wrapf(err, "failed to get dates for %s", future.TradeCode))
		}

		if futureDate.StartDate == nil {
			date := future.LastDayOfAppeal.Add(-90 * 24 * time.Hour)
			futureDate.StartDate = &date

			if from == nil {
				from = &date
			}
		}

		prices, err := rawPriceStore.GetPrices(ctx, future.TradeCode)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "failed to get prices for %s", future.TradeCode))
		}

		for _, price := range prices {
			if price.Datetime.Before(*from) || price.Datetime.Before(*futureDate.StartDate) {
				continue
			}

			// Ставим окно в 2 дня между последней датой обращения фьюча и новым фьючом
			if price.Datetime.After(future.LastDayOfAppeal.Add(2 * 24 * time.Hour)) {
				continue
			}

			futuresHistory[future.InstrumentType] = append(futuresHistory[future.InstrumentType], price)
		}

		futureDate.StartDate = future.LastDayOfAppeal
	}

	println("Start writing to file")

	for instrumentType, history := range futuresHistory {
		to = &history[len(history)-1].Datetime
		filename := fmt.Sprintf("%s-%s-%s", instrumentType, from.Format(time.DateOnly), to.Format(time.DateOnly))
		err = exporter.ExportToFile(
			ctx,
			instrumentType,
			history,
			filename,
		)
		if err != nil {
			log.Fatal(err)
		}
	}

	println("DONE!", len(futures))
}
