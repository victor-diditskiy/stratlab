package collector

import (
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/finam"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/downloader"
	"github.com/victor-diditskiy/finam-downloader/internal/finam/scanner"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
)

func Collect(ticker string, from, to time.Time) ([][]string, error) {
	var dataset [][]string
	for {
		time.Sleep(250 * time.Millisecond)
		localFrom := to.AddDate(0, 0, -consts.DayInterval)
		if localFrom.Before(from) {
			localFrom = from
		}

		data, err := downloader.DownloadData(ticker, localFrom, to)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to export data for internal from %s until %s", from.Format(consts.DateFormat), from.Format(consts.DateFormat))
		}

		rows := strings.Split(string(data), "\r\n")

		// Если нет котировок за запрошенный интервал
		if len(rows) == 1 {
			break
		}

		// Исключаем первую строку с заголовками
		// последняя строка в выгрузке - пустая
		rows = rows[1 : len(rows)-1]
		println(fmt.Sprintf("%s - from: %s, to: %s; num rows: %d", ticker, localFrom.Format(consts.DateFormat), to.Format(consts.DateFormat), len(rows)))

		dataset = append(dataset, rows)

		// Если достигли дата начала выборки
		if localFrom == from {
			break
		}

		to = localFrom.AddDate(0, 0, -1)
	}

	return dataset, nil
}

func CollectV2(ticker string, from, to time.Time) ([]*finam.ExportRow, error) {
	var dataset []*finam.ExportRow
	for {
		time.Sleep(100 * time.Millisecond)
		localFrom := to.AddDate(0, 0, -consts.DayInterval)
		if localFrom.Before(from) {
			localFrom = from
		}

		data, err := downloader.DownloadData(ticker, localFrom, to)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to export data for internal from %s until %s", from.Format(consts.DateFormat), from.Format(consts.DateFormat))
		}

		rows := strings.Split(string(data), "\r\n")

		// Если нет котировок за запрошенный интервал
		if len(rows) == 1 {
			break
		}

		// Исключаем первую строку с заголовками
		// последняя строка в выгрузке - пустая
		rows = rows[1 : len(rows)-1]

		for _, row := range rows {
			finamRow, err := scanner.ParseFinamRow([]byte(row))
			if err != nil {
				return nil, errors.Wrap(err, "failed to parse row to finam row struct")
			}

			dataset = append(dataset, finamRow)
		}

		// Если достигли дата начала выборки
		if localFrom == from {
			break
		}

		to = localFrom.AddDate(0, 0, -1)
	}

	return dataset, nil
}
