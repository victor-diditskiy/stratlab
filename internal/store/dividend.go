package store

import "time"

// Dividend represents a planned dividend record
type Dividend struct {
	ID              int64
	Ticker          string
	CompanyName     string
	Amount          float64
	Currency        string
	CutOffDate      time.Time
	PaymentDate     *time.Time
	LastTradingDate *time.Time
	Quarter         string
	Profit          *float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// OrderByField поле для сортировки
type OrderByField string

// Поля для сортировки
const (
	OrderByCutOffDate  OrderByField = "cut_off_date"
	OrderByPaymentDate OrderByField = "payment_date"
	OrderByAmount      OrderByField = "amount"
	OrderByTicker      OrderByField = "ticker"
	OrderByCreatedAt   OrderByField = "created_at"
)

// OrderDirection направление сортировки
type OrderDirection string

const (
	OrderAsc  OrderDirection = "ASC"
	OrderDesc OrderDirection = "DESC"
)

// DividendFilter фильтр для поиска дивидендов
type DividendFilter struct {
	Ticker         string
	Tickers        []string
	FromDate       *time.Time
	ToDate         *time.Time
	CutOffDate     *time.Time
	Currency       string
	Quarter        string
	MinAmount      *float64
	MaxAmount      *float64
	Limit          int
	Offset         int
	Broker         string // Фильтр по брокеру (alfa/finam) - выполняет join с margin_trading_support
	OrderBy        OrderByField
	OrderDirection OrderDirection
}

// NewDividendFilter creates a new DividendFilter with default values
func NewDividendFilter() *DividendFilter {
	return &DividendFilter{Limit: 100}
}
