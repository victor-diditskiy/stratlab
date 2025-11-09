package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	securitiesStore := store.NewSecurities(db)

	shares, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Fatal(err)
	}
	for _, share := range shares {
		_, ok := consts.FinamEM[share.TradeCode]
		if !ok {
			println(fmt.Sprintf("%s", share.TradeCode))
			//println(fmt.Sprintf("%s - %s", share.TradeCode, share.EmitentFullName))
		}
	}
}
