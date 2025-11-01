package exporter

import (
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"io"
	"log"
	"net/http"
)

type MoexCandlesResponse struct {
	Candles struct {
		Data []interface{}
	}
}

func ExportData(ticker string, date string, offset int) (*MoexCandlesResponse, error) {
	params := fmt.Sprintf("from=%s&till=%s&interval=1&start=%d", date, date, offset)
	tickerCandlesURL := fmt.Sprintf(consts.MoexCandlesURL, ticker)
	tickerCandlesURL = fmt.Sprintf("%s?%s", tickerCandlesURL, params)
	resp, err := http.Get(tickerCandlesURL)
	if err != nil {
		return nil, errors.Wrap(err, "failed to export data")
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse finam response")
	}

	moexCandlesResp := &MoexCandlesResponse{}
	err = json.Unmarshal(data, &moexCandlesResp)
	if err != nil {
		log.Fatal(errors.Wrap(err, "failed to unmarshal moex resp"))
	}

	return moexCandlesResp, nil
}
