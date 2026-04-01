package main

import (
	"context"
	"database/sql"
	"fmt"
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

	dayDuration = 24 * time.Hour
	periods     = []time.Duration{
		7 * dayDuration,
		14 * dayDuration,
		30 * dayDuration,
		90 * dayDuration,
		180 * dayDuration,
	}
	ticker = "ENPG"
)

// Неправильный алгоритм
// * Обойти все тикеры акций
//   - Для каждого тикера достаем все дневные цены
//   - Преобразовываем слайс в мапу с ключем в виде даты
//   - Для каждого тикера достаем все sma
//   - Преобразовываем слайс в мапу с ключем в виде даты
//   - Формируем список дат торгов по дневным ценам
//   - Обходим все даты торгов
// 	 	- Считаем моментумы
// 			* для sma5/sma50
// 			* для sma10/sma100
// 			* для sma20/sma200
//      - Добавляем моментум в список с тикером и датой

// Алгоритм
// * Обойти все тикеры акций
//   - Для каждого тикера достаем все дневные цены
//   - Преобразовываем слайс в мапу с ключем в виде даты
//   - Для каждого тикера достаем все моментумы
//   - Преобразовываем слайс в мапу с ключем в виде даты
//   - Формируем список дат торгов по дневным ценам
//   - Обходим все даты торгов
//   - Если на дату торгов моментум 20/200 > 0
//   - Для каждого периода
//   - Берем цену на окончание периода
//   - Считаем разницу с ценой покупки и доходность
//   - Сохраняем цену покупки, продажи и доходность
//     -
//   - Добавляем моментум в список с тикером и датой
//
// *
// * Вопросы:
//   - Как лучше хранить
//
// *
// *
// *
func main() {
	ctx := context.Background()

	db, err := sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	st := store.NewStore(db)
	securitiesStore := store.NewSecurities(db)

	shares, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Fatal(err)
	}

	for _, share := range shares {
		err = calculateMomentumProfit(ctx, share.TradeCode, st)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "failed to calculate momentum profit for %s", share.TradeCode))
		}

		println(fmt.Sprintf("%s calculated", share.TradeCode))
	}

	println("Done!")
}

func calculateMomentumProfit(ctx context.Context, ticker string, st *store.Store) error {
	koefs, err := st.GetMomentumKoefs(ctx, ticker)
	if err != nil {
		log.Fatal(errors.Wrap(err, "failed to get momentum koefs"))
	}

	dailyPrices, err := st.GetDailyPricesForTicker(ctx, ticker)
	if err != nil {
		log.Fatal(errors.Wrap(err, "failed to get daily prices"))
	}

	koefMap := lo.SliceToMap(koefs, func(momentumKoef *store.MomentumKoefs) (string, *store.MomentumKoefs) {
		return momentumKoef.Date, momentumKoef
	})

	dailyPriceMap := lo.SliceToMap(dailyPrices, func(price *store.Price1m) (string, *store.Price1m) {
		return price.Datetime.Format(time.DateOnly), price
	})

	var tradingDates []string
	for _, price := range dailyPrices {
		tradingDates = append(tradingDates, price.Datetime.Format(time.DateOnly))
	}
	if len(tradingDates) == 0 {
		println(fmt.Sprintf("no price history for %s", ticker))
		return nil
	}

	lastTradingDate := tradingDates[len(tradingDates)-1]

	tradingDateMap := lo.SliceToMap(tradingDates, func(date string) (string, struct{}) {
		return date, struct{}{}
	})

	var momentumPrices []*store.MomentumPrice
	for _, date := range tradingDates {
		datetime, err := time.Parse(time.DateOnly, date)
		if err != nil {
			log.Fatal(errors.Wrapf(err, "failed to parse date %s", date))
		}

		openPrice, ok := dailyPriceMap[date]
		if !ok {
			return fmt.Errorf("failed to get daily price for opening period %s", date)
		}

		momentumPrice := &store.MomentumPrice{
			Ticker:      ticker,
			OpeningDate: &datetime,
		}
		for _, period := range periods {
			closeTradingDate, err := getTradeDate(tradingDateMap, datetime, period, lastTradingDate)
			if err != nil {
				return errors.Wrapf(err, "failed to get trading day for closing period, cur date %s, period %d", date, period/dayDuration)
			}

			closePeriodPrice, ok := dailyPriceMap[closeTradingDate.Format(time.DateOnly)]
			if !ok {
				return fmt.Errorf("failed to get daily price for close date %s", closeTradingDate.Format(time.DateOnly))
			}

			switch period {
			case 7 * dayDuration:
				momentumPrice.Period7dClosingDate = closeTradingDate
				momentumPrice.Period7dOpenPrice = openPrice.Close
				momentumPrice.Period7dClosePrice = closePeriodPrice.Close
				momentumPrice.Period7dProfit = closePeriodPrice.Close - openPrice.Close

			case 14 * dayDuration:
				momentumPrice.Period14dClosingDate = closeTradingDate
				momentumPrice.Period14dOpenPrice = openPrice.Close
				momentumPrice.Period14dClosePrice = closePeriodPrice.Close
				momentumPrice.Period14dProfit = closePeriodPrice.Close - openPrice.Close

			case 30 * dayDuration:
				momentumPrice.Period30dClosingDate = closeTradingDate
				momentumPrice.Period30dOpenPrice = openPrice.Close
				momentumPrice.Period30dClosePrice = closePeriodPrice.Close
				momentumPrice.Period30dProfit = closePeriodPrice.Close - openPrice.Close

			case 90 * dayDuration:
				momentumPrice.Period90dClosingDate = closeTradingDate
				momentumPrice.Period90dOpenPrice = openPrice.Close
				momentumPrice.Period90dClosePrice = closePeriodPrice.Close
				momentumPrice.Period90dProfit = closePeriodPrice.Close - openPrice.Close

			case 180 * dayDuration:
				momentumPrice.Period180dClosingDate = closeTradingDate
				momentumPrice.Period180dOpenPrice = openPrice.Close
				momentumPrice.Period180dClosePrice = closePeriodPrice.Close
				momentumPrice.Period180dProfit = closePeriodPrice.Close - openPrice.Close
			}
		}

		momentumPrices = append(momentumPrices, momentumPrice)
	}

	err = st.SaveMomentumPrices(ctx, momentumPrices)
	if err != nil {
		return errors.Wrapf(err, "failed to save momentum prices for ticker %s", ticker)
	}
	println(len(momentumPrices), len(dailyPriceMap), len(koefMap), err)

	return nil
}

func getTradeDate(tradingDates map[string]struct{}, curDate time.Time, period time.Duration, lastTradingDateStr string) (*time.Time, error) {
	targetDate := curDate.Add(period)
	lastTradingDate, err := time.Parse(time.DateOnly, lastTradingDateStr)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to parse last trading date %s", lastTradingDateStr)
	}

	i := 0
	for {
		i++

		if targetDate.After(lastTradingDate) {
			return &lastTradingDate, nil
		}

		// Если кол-во итераций превысило длинну мапы, значит искомой даты нет в списке
		if i >= len(tradingDates) {
			return nil, fmt.Errorf("unable to find date %s", targetDate.Format(time.DateOnly))
		}

		_, ok := tradingDates[targetDate.Format(time.DateOnly)]
		if !ok {
			targetDate = targetDate.Add(dayDuration)

			continue
		}

		return &targetDate, nil
	}
}
