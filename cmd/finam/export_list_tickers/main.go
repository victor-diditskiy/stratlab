package main

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/collector"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/saver"
	"golang.org/x/sync/errgroup"
)

var (
	fromDate = "2015-01-01T00:00:00Z"
	toDate   = "2025-09-09T00:00:00Z"
	_        = []string{
		"LKOH",
		"GAZP",
		"SBER",
		"TATN",
		"T",
		"NVTK",
		"YDEX",
		"GMKN",
		"PLZL",
		"ROSN",
		"SBERP",
		"SNGSP",
		"SNGS",
		"VTBR",
		"IRAO",
		"MOEX",
		"CHMF",
		"PIKK",
		"NLMK",
		"MTSS",
		"TATNP",
		"HEAD",
		"RUAL",
		"AFLT",
		"SVCB",
		"ALRS",
		"PHOR",
		"MAGN",
		"RTKM",
		"CBOM",
		"AFKS",
		"TRNFP",
		"BSPB",
		"VKCO",
		"FLOT",
		"ENPG",
		"POSI",
		"MDMG",
		"RENI",
		"MSNG",
		"UGLD",
		"UPRO",
		"ASTR",
		"HYDR",
		"FEES",
		"MGNT",
		"X5",
	}
	tickers = []string{
		"ROSN",
		"IRAO",
		"HEAD",
		"ALRS",
	}
)

func main() {
	ctx := context.Background()

	from, err := time.Parse(time.RFC3339, fromDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse from date"))
	}

	to, err := time.Parse(time.RFC3339, toDate)
	if err != nil {
		panic(errors.Wrapf(err, "failed to parse to date"))
	}

	egroup, ctx := errgroup.WithContext(ctx)
	for _, ticker := range tickers {
		egroup.Go(func() error {
			dataset, err := collector.Collect(ticker, from, to)
			if err != nil {
				return errors.Wrapf(err, "failed to collect by ticker %s", ticker)
			}

			filename := fmt.Sprintf("%s-%s-%s.txt", ticker, from.Format(consts.DateFormat), to.Format(consts.DateFormat))
			err = saver.SaveToFile(filename, consts.SharesDir, consts.TitleRow, dataset)
			if err != nil {
				return errors.Wrapf(err, "failed to save data to file %s", ticker)
			}
			println(fmt.Sprintf("%s done", ticker))

			return nil
		})
	}

	err = egroup.Wait()
	if err != nil {
		panic(errors.Wrap(err, "one or more async group failed"))
	}

	println("done")
}
