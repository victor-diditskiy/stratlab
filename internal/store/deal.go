package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// DealStoreInterface defines the interface for deal store operations
type DealStoreInterface interface {
	SaveDeals(ctx context.Context, dealList []*Deal) error
	FindBy(ctx context.Context, filter DealFilter) ([]*Deal, error)
}

type DealType string

const (
	DealTypeShort DealType = "short"
	DealTypeLong  DealType = "long"
)

func (t DealType) String() string {
	return string(t)
}

// DealTypeValue возвращает тип сделки: приоритет у Type, иначе — алиас DealType.
// Поля Type и DealType — взаимозаменяемые алиасы; код может заполнять любое из них.
func (d *Deal) DealTypeValue() DealType {
	if d.Type != "" {
		return d.Type
	}
	return d.DealType
}

type Deal struct {
	ReportOrdinal *int `json:"report_ordinal"` // Порядок факта в отчёте; nil для legacy.

	ID          string
	ExecutionID string
	Ticker      string
	Type        DealType
	DealType    DealType // Alias for Type
	InDate      time.Time
	OutDate     time.Time
	InPrice     float64
	OutPrice    float64
	Size        int64
	Commission  float64
	Bars        int

	// P/L per unit (includes commission)
	ProfitSingle float64
	// Total P/L
	Profit float64
	// P/L %
	ProfitRel float64

	// Maximum Favorable Excursion (maximum profit during the trade)
	MFESingle float64
	MFE       float64
	// MFE %
	MFERel float64
	// Date when MFE was reached
	MFEDate time.Time

	// Maximum Adverse Excursion (maximum loss during the trade)
	MAE       float64
	MAESingle float64
	// MAE %
	MAERel float64
	// Date when MAE was reached
	MAEDate time.Time

	// MFE for each day of holding the position
	DailyMFE []float64
	// MAE for each day of holding the position
	DailyMAE []float64

	// Slippage: total slippage (entry + exit)
	Slippage    float64
	SlippageRel float64
	// Separate slippage for entry and exit
	SlippageIn     float64
	SlippageInRel  float64
	SlippageOut    float64
	SlippageOutRel float64
	Metadata       json.RawMessage

	CreatedAt time.Time

	InPrices  []*PriceCandle
	OutPrices []*PriceCandle
	History   []*PriceCandle
}

type DealFilter struct {
	ExecutionID string
	Ticker      string
	DealType    string
	Limit       int
}

func placeholders(n, offset int) string {
	var result []string
	for i := 1; i <= n; i++ {
		result = append(result, "$"+formatInt(offset+i))
	}
	return strings.Join(result, ", ")
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	// reverse
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

func toJSON(arr []float64) string {
	if arr == nil {
		return "[]"
	}
	b, _ := json.Marshal(arr)
	return string(b)
}
