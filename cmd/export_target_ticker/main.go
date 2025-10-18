package main

import (
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/saver"
)

var (
	fromDate = "2025-01-01T00:00:00Z"
	toDate   = "2025-09-09T00:00:00Z"
	ticker   = "LKOH"
)

func main() {
	from, err := time.Parse(time.RFC3339, fromDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse from date"))
	}

	to, err := time.Parse(time.RFC3339, toDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse to date"))
	}

	dataset, err := collector.Collect(ticker, from, to)
	if err != nil {
		panic(errors.Wrapf(err, "failed to collect by ticker %s", ticker))
	}

	filename := fmt.Sprintf("%s-%s-%s.txt", ticker, from.Format(consts.DateFormat), to.Format(consts.DateFormat))
	err = saver.SaveToFile(filename, consts.SharesDir, consts.TitleRow, dataset)
	if err != nil {
		panic(errors.Wrapf(err, "failed to save data to file %s", ticker))
	}

	println("done")
}
