package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"golang.org/x/sync/errgroup"
	"log"
)

func main() {
	ctx := context.Background()

	err := handle(ctx)
	if err != nil {
		log.Fatal(err)
	}
}

func handle(ctx context.Context) error {

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	rawPriceStore := store.NewRawPrice(db)
	securitiesStore := store.NewSecurities(db)
	priceUpdater := price.NewPriceUpdater(rawPriceStore)

	shares, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		return errors.Wrap(err, "failed to get securities")
	}

	eg := errgroup.Group{}
	//t := &store.Security{TradeCode: "LKOH"}
	//shares = []*store.Security{t}

	for _, share := range shares {
		ticker := share.TradeCode
		f := func() error {
			prices, err := rawPriceStore.GetPrices(ctx, ticker)
			if err != nil {
				return errors.Wrapf(err, "failed to get prices for ticker %s", ticker)
			}

			println(fmt.Sprintf("Updating %s price candles started", ticker))

			err = priceUpdater.UpdatePriceCandles(ctx, share.TradeCode, prices)
			if err != nil {
				return errors.Wrapf(err, "failed to update price candles for ticker %s", share.TradeCode)
			}

			println(fmt.Sprintf("Updating %s price candles finished", ticker))

			return nil
		}

		eg.Go(f)
	}

	err = eg.Wait()
	if err != nil {
		return errors.Wrap(err, "failed to update price candles")
	}

	return nil
}
