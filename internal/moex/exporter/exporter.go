package exporter

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
)

type SecurityType int

type MoexCandlesResponse struct {
	Candles struct {
		Data []interface{}
	}
}

var (
	Shares  SecurityType = 1
	Futures SecurityType = 2
	Index   SecurityType = 3
)

// moexCandlesURL — URL шаблон для MOEX API. Вынесен в переменную для тестирования.
var moexCandlesURL = consts.MoexCandlesURL

// MoexClient интерфейс для получения данных с MOEX
type MoexClient interface {
	ExportData(securityType SecurityType, ticker string, date string, offset int) (*MoexCandlesResponse, error)
}

// defaultMoexClient реализует MoexClient через реальный API
type defaultMoexClient struct{}

func (d *defaultMoexClient) ExportData(securityType SecurityType, ticker string, date string, offset int) (*MoexCandlesResponse, error) {
	return ExportData(securityType, ticker, date, offset)
}

// NewDefaultMoexClient создаёт клиент с реализацией по умолчанию
func NewDefaultMoexClient() MoexClient {
	return &defaultMoexClient{}
}

func ExportData(securityType SecurityType, ticker string, date string, offset int) (*MoexCandlesResponse, error) {
	var tickerCandlesURL string
	switch securityType {
	case Futures:
		tickerCandlesURL = fmt.Sprintf(moexCandlesURL, "futures", "forts", ticker)
	case Index:
		tickerCandlesURL = fmt.Sprintf(moexCandlesURL, "stock", "index", ticker)
	default:
		tickerCandlesURL = fmt.Sprintf(moexCandlesURL, "stock", "shares", ticker)
	}

	params := fmt.Sprintf("from=%s&till=%s&interval=1&start=%d", date, date, offset)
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
