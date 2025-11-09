package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"sort"
	"time"
)

const (
	futuresHistoryPeriod = 24 * 203 * time.Hour
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	rawPriceStore := store.NewRawPrice(db)
	securitiesStore := store.NewSecurities(db)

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

	var history []*store.Price
	var startDate *time.Time
	for _, future := range futures {
		if startDate == nil {
			date := future.LastDayOfAppeal.Add(-90 * 24 * time.Hour)
			startDate = &date
		}

		prices, err := rawPriceStore.GetPrices(ctx, future.TradeCode)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "failed to get prices for %s", future.TradeCode))
		}

		for _, price := range prices {
			if price.Datetime.Before(*startDate) {
				continue
			}

			// Ставим окно в 2 дня между последней датой обращения фьюча и новым фьючом
			if price.Datetime.After(future.LastDayOfAppeal.Add(2 * 24 * time.Hour)) {
				continue
			}

			history = append(history, price)
		}

		startDate = future.LastDayOfAppeal
		println(len(history))

		l := []*store.Price{history[len(history)-2], history[len(history)-1]}
		println(len(l))
	}

	// TODO: сделать экспорт в финамовском формате
	println(len(futures))
}
