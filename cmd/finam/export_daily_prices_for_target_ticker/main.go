package main

import (
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/exporter/daily_prices"
	"log"

	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/scanner"
	"github.com/victor-diditskiy/finam-downloader/internal/saver"
)

const (
	Ticker = "LKOH"
)

func main() {
	filename := fmt.Sprintf("%s-01.01.2025-09.09.2025.txt", Ticker)
	rows, err := scanner.ScanFile(consts.SharesDir, filename)
	if err != nil {
		log.Fatalf("failed to scan file %s: %+v", filename, err)
	}

	exportData := daily_prices.ConvertData(rows)

	err = saver.SaveToFileV2("stats.csv", "daily_prices", consts.TitleDailyPricesRow, exportData)
	if err != nil {
		log.Fatalf("failed to save daily prices to file: %+v", err)
	}
}
