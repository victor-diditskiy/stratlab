package daily_prices

import (
	"fmt"
	"sort"

	"github.com/victor-diditskiy/finam-downloader/internal/finam"
)

const dateLayout = "2006-01-02"

type dailyPrice struct {
	ticker    string
	date      string
	dateOrder string
	openAt    finam.ExportRow
	closeAt   finam.ExportRow
	high      float64
	low       float64
	volume    int64
	liquidity float64
}

// ConvertData aggregates Finam intraday export rows into daily CSV records.
// Each output record follows the TitleDailyPricesRow column order.
func ConvertData(rows []*finam.ExportRow) []string {
	pricesByDay := make(map[string]*dailyPrice)
	for _, row := range rows {
		if row == nil {
			continue
		}

		date := row.Datetime.Format(dateLayout)
		key := row.Ticker + "\x00" + date
		price, ok := pricesByDay[key]
		if !ok {
			price = &dailyPrice{
				ticker:    row.Ticker,
				date:      date,
				dateOrder: date,
				openAt:    *row,
				closeAt:   *row,
				high:      row.High,
				low:       row.Low,
			}
			pricesByDay[key] = price
		} else {
			if row.Datetime.Before(price.openAt.Datetime) {
				price.openAt = *row
			}
			if row.Datetime.After(price.closeAt.Datetime) || row.Datetime.Equal(price.closeAt.Datetime) {
				price.closeAt = *row
			}
			if row.High > price.high {
				price.high = row.High
			}
			if row.Low < price.low {
				price.low = row.Low
			}
		}
		price.volume += row.Vol
		price.liquidity += row.Close * float64(row.Vol)
	}

	prices := make([]*dailyPrice, 0, len(pricesByDay))
	for _, price := range pricesByDay {
		prices = append(prices, price)
	}
	sort.Slice(prices, func(i, j int) bool {
		if prices[i].dateOrder == prices[j].dateOrder {
			return prices[i].ticker < prices[j].ticker
		}
		return prices[i].dateOrder < prices[j].dateOrder
	})

	result := make([]string, 0, len(prices))
	for _, price := range prices {
		result = append(result, fmt.Sprintf("%s,%s,%f,%f,%f,%f,%d,%f",
			price.date,
			price.ticker,
			price.openAt.Open,
			price.closeAt.Close,
			price.low,
			price.high,
			price.volume,
			price.liquidity,
		))
	}
	return result
}
