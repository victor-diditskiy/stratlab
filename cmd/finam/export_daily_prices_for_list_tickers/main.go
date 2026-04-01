package main

import (
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/exporter/daily_prices"
	"log"

	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/scanner"
	"github.com/victor-diditskiy/finam-downloader/internal/saver"
)

func main() {
	var exportData []string
	for _, ticker := range consts.Tickers {
		filename := fmt.Sprintf("%s-01.01.2015-09.09.2025.txt", ticker)

		println(fmt.Sprintf("parse %s", filename))

		rows, err := scanner.ScanFile(consts.SharesDir, filename)
		if err != nil {
			log.Fatalf("failed to scan file %s: %+v", filename, err)
		}

		exportDataByTicker := daily_prices.ConvertData(rows)

		exportData = append(exportData, exportDataByTicker...)
	}

	println(fmt.Sprintf("export to %s", "stats_all_tickers.csv"))
	err := saver.SaveToFileV2("stats_all_tickers.csv", "daily_prices", consts.TitleDailyPricesRow, exportData)
	if err != nil {
		log.Fatalf("failed to save daily prices to file: %+v", err)
	}
}
