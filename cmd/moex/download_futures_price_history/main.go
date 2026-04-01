package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"sync"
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

	storePriceChan := make(chan []*store.Price1m)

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
	wg.Add(len(futures))
	for _, future := range futures {
		go func(future *store.Security) {
			defer wg.Done()
			println(fmt.Sprintf("%s start collecting prices", future.TradeCode))

			to := future.LastDayOfAppeal
			from := to.Add(-futuresHistoryPeriod)

			err = collector.Collect(ctx, exporter.Futures, future.TradeCode, from, *to, storePriceChan)
			if err != nil {
				log.Fatal(errors.Wrapf(err, "failed to collect prices for ticker %s", future.TradeCode))
			}

			println(fmt.Sprintf("%s collecting finished", future.TradeCode))
		}(future)
	}

	wg.Wait()
	close(storePriceChan)
	println("Prices downloaded")
}
