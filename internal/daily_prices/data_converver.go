package daily_prices

import (
	"fmt"
	"strings"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/finam"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func ConvertData(dataset []*finam.ExportRow) types.ExportDataSet {
	var dailyPrices []*finam.ExportRow
	var dailyVolume int64
	var liquidity float64

	for j := 0; j < len(dataset); j++ {
		cur := dataset[j]

		averagePrice := (cur.Open + cur.Close) / 2
		dailyVolume += cur.Vol
		liquidity += float64(cur.Vol) * averagePrice

		if j+1 < len(dataset) {
			if cur.Datetime.Format(time.DateOnly) != dataset[j+1].Datetime.Format(time.DateOnly) {
				cur.DailyVolume = dailyVolume
				cur.Liquidity = liquidity
				dailyPrices = append(dailyPrices, cur)

				dailyVolume = 0
				liquidity = 0
			}
		}

		if j == len(dataset)-1 {
			cur.DailyVolume = dailyVolume
			cur.Liquidity = liquidity
			dailyPrices = append(dailyPrices, cur)

			dailyVolume = 0
			liquidity = 0
		}
	}

	var dailyPricesExportFormat types.ExportDataSet
	for _, dailyPrice := range dailyPrices {
		dailyPricesExportFormat = append(dailyPricesExportFormat, fmt.Sprintf(
			"%s,%s,\"%s\",\"%s\",\"%s\",\"%s\", %s,\"%s\"",
			dailyPrice.Datetime.Format("02.01.2006"),
			dailyPrice.Ticker,
			strings.Replace(fmt.Sprintf("%.2f", dailyPrice.Open), ".", ",", 1),
			strings.Replace(fmt.Sprintf("%.2f", dailyPrice.Close), ".", ",", 1),
			strings.Replace(fmt.Sprintf("%.2f", dailyPrice.Low), ".", ",", 1),
			strings.Replace(fmt.Sprintf("%.2f", dailyPrice.High), ".", ",", 1),
			fmt.Sprintf("%d", dailyPrice.DailyVolume),
			strings.Replace(fmt.Sprintf("%.2f", dailyPrice.Liquidity), ".", ",", 1),
		))
	}

	return dailyPricesExportFormat
}
