package exporter

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
)

func ExportData(ticker string, from, to time.Time) ([]byte, error) {
	baseParams := buildBaseParams(ticker)
	generatedDateParams := buildDataParams(from, to)

	finamURL := fmt.Sprintf("%s?%s&%s&token=%s", consts.FinamURL, baseParams, generatedDateParams, consts.FinamToken)
	resp, err := http.Get(finamURL)
	if err != nil {
		return nil, errors.Wrap(err, "failed to export data")
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse finam response")
	}

	return data, nil
}

func buildBaseParams(ticker string) string {
	return fmt.Sprintf(consts.BaseParams, ticker, ticker, ticker)
}
func buildDataParams(from, to time.Time) string {
	p := fmt.Sprintf("&yf=%d&yt=%d&df=%d&dt=%d&mf=%d&mt=%d&from=%s&to=%s",
		from.Year(), to.Year(),
		from.Day(), to.Day(),
		from.Month()-1, to.Month()-1,
		from.Format(consts.DateFormat),
		to.Format(consts.DateFormat),
	)

	return p
}
