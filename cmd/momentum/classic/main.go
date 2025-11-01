package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"time"
)

var (
	rawDates = map[string]struct{}{
		"2025-01-20": {},
		"2025-04-21": {},
		"2025-07-21": {},
		"2025-09-22": {},
	}
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	st := store.NewStore(db)

	dates := map[time.Time]struct{}{}
	for rawDate, _ := range rawDates {
		var t time.Time
		t, err = time.Parse(time.DateOnly, rawDate)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "date %s", rawDate))
		}

		dates[t] = struct{}{}
	}

	dateSlice := lo.MapToSlice(dates, func(key time.Time, value struct{}) time.Time {
		return key
	})

	m, err := st.GetMomentumKoefs(ctx, dateSlice)
	if err != nil {
		log.Fatal(errors.Wrap(err, "failed to get momentum koefs"))
	}

	println(len(m), err)
}
