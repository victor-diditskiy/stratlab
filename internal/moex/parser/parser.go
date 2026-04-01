package parser

import (
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"math"
	"time"
)

func ParseMoexRow(ticker string, row []interface{}) (*store.Price1m, error) {
	if len(row) != 8 {
		// В исходных данных есть ошибка скливания датасетов, пример:
		// LKOH,1,150318,184900,140.25,140.25,140.25,140.25,480LKOH,1,150319,100000,141.14,142.43,141.14,141.76,461460
		return nil, nil
		//		return nil, fmt.Errorf("expected to get 9 parts, but %d given: row: %s", len(parts), string(row))
	}

	datetimeStr := row[7].(string)
	datetime, err := time.Parse(time.DateTime, datetimeStr)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse date")
	}
	datetime = datetime.In(time.Local).Add(-3 * time.Hour)
	datetime = datetime.Add(time.Second)

	open, err := GetFloatVal(row[0])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	closeVal, err := GetFloatVal(row[1])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	high, err := GetFloatVal(row[2])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	low, err := GetFloatVal(row[3])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	value, err := GetFloatVal(row[4])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	volume, err := GetFloatVal(row[5])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open price")
	}

	return &store.Price1m{
		Ticker:    ticker,
		Datetime:  datetime,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     closeVal,
		Vol:       int64(volume),
		Liquidity: value,
	}, nil
}

func GetFloatVal(unk interface{}) (float64, error) {
	switch i := unk.(type) {
	case float64:
		return i, nil
	case float32:
		return float64(i), nil
	case int64:
		return float64(i), nil
		// ...other cases...
	default:
		return math.NaN(), errors.New("getFloat: unknown value is of incompatible type")
	}
}
