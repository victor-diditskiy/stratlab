package scanner

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/finam"
)

var (
	datetimeRegexp = regexp.MustCompile("([01-9]{2})([01-9]{2})([01-9]{2})")
)

func ScanFile(dir, filename string) ([]*finam.ExportRow, error) {
	// Open the file
	file, err := os.Open(fmt.Sprintf("%s/%s", dir, filename))
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close() // Ensure the file is closed

	// Create a new scanner
	scanner := bufio.NewScanner(file)

	var rows []*finam.ExportRow

	i := -1
	// Iterate through lines
	for scanner.Scan() {
		i++
		if i == 0 {
			continue
		}

		line := scanner.Text()

		finamRow, err := ParseFinamRow(scanner.Bytes())
		if err != nil {
			return nil, fmt.Errorf("failed to parse row %s: %s", line, err)
		}

		if finamRow != nil {
			rows = append(rows, finamRow)
		}
	}

	// Check for errors during scanning
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	return rows, nil
}

func ParseFinamRow(row []byte) (*finam.ExportRow, error) {
	parts := strings.Split(string(row), ",")

	if len(parts) != 9 {
		// В исходных данных есть ошибка скливания датасетов, пример:
		// LKOH,1,150318,184900,140.25,140.25,140.25,140.25,480LKOH,1,150319,100000,141.14,142.43,141.14,141.76,461460
		return nil, nil
		//		return nil, fmt.Errorf("expected to get 9 parts, but %d given: row: %s", len(parts), string(row))
	}

	year, month, day, err := getDatetimeParts(parts[2])
	if err != nil {
		log.Fatalf("failed to parse date: %+v", err)
	}

	hour, minute, sec, err := getDatetimeParts(parts[3])
	if err != nil {
		log.Fatalf("failed to parse date: %+v", err)
	}

	datetime := time.Date(2000+year, time.Month(month), day, hour, minute, sec, 0, time.Local)

	open, err := strconv.ParseFloat(parts[4], 64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse open value")
	}

	high, err := strconv.ParseFloat(parts[5], 64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse high value")
	}

	low, err := strconv.ParseFloat(parts[6], 64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse low value")
	}

	closeVal, err := strconv.ParseFloat(parts[7], 64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse close value")
	}

	vol, err := strconv.ParseInt(parts[8], 10, 64)
	if err != nil {
		vol = 0
		// skip vol parsing error
		//return nil, errors.Wrap(err, "failed to parse vol value")
	}

	return &finam.ExportRow{
		Ticker:   parts[0],
		Datetime: datetime,
		Open:     open,
		High:     high,
		Low:      low,
		Close:    closeVal,
		Vol:      vol,
	}, nil
}

func getDatetimeParts(data string) (int, int, int, error) {
	datetimeParts := datetimeRegexp.FindAllSubmatch([]byte(data), -1)

	if len(datetimeParts) == 0 || len(datetimeParts[0]) != 4 {
		return 0, 0, 0, fmt.Errorf("invalid datetime format: %s", string(data))
	}

	part1, err := strconv.ParseInt(string(datetimeParts[0][1]), 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid %d part: %s", 1, string(datetimeParts[0][1]))
	}

	part2, err := strconv.ParseInt(string(datetimeParts[0][2]), 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid %d part: %s", 2, string(datetimeParts[0][2]))
	}

	part3, err := strconv.ParseInt(string(datetimeParts[0][3]), 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid %d part: %s", 3, string(datetimeParts[0][3]))
	}

	return int(part1), int(part2), int(part3), nil
}
