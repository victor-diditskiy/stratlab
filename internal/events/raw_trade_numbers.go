package events

import (
	"fmt"
	"math"

	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// RawTradeNumber хранит исходное значение независимо от возможности финансового apply.
// Present отличает отсутствующее поле от явно переданной пустой строки.
type RawTradeNumber struct {
	Present bool   `json:"present"`
	Text    string `json:"text"`
}

// Decimal не округляет исходное значение и не заменяет ошибку нулём.
func (n RawTradeNumber) Decimal() (decimal.Decimal, error) {
	if !n.Present {
		return decimal.Decimal{}, fmt.Errorf("raw number missing")
	}
	if n.Text == "" {
		return decimal.Decimal{}, fmt.Errorf("raw number empty")
	}
	value, err := decimal.NewFromString(n.Text)
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("raw number invalid: %w", err)
	}
	if err := types.ValidateQuantityDomain(value); err != nil {
		return decimal.Decimal{}, err
	}
	return value, nil
}

// RawTradeNumbers — broker evidence до legacy conversion; nil в TradeEvent означает legacy.
type RawTradeNumbers struct {
	Price    RawTradeNumber `json:"price"`
	Quantity RawTradeNumber `json:"quantity"`
}

// LegacyValues вызывается на границе financial apply после durable intake и attribution.
// Неточная, но конечная float64 цена сохраняет арифметику T-34; overflow запрещён.
func (n RawTradeNumbers) LegacyValues() (float64, decimal.Decimal, error) {
	price, err := n.Price.Decimal()
	if err != nil {
		return 0, decimal.Decimal{}, fmt.Errorf("price: %w", err)
	}
	quantity, err := n.Quantity.Decimal()
	if err != nil {
		return 0, decimal.Decimal{}, fmt.Errorf("quantity: %w", err)
	}
	converted, _ := price.Float64()
	if math.IsInf(converted, 0) || math.IsNaN(converted) {
		return 0, decimal.Decimal{}, fmt.Errorf("price exceeds finite float64 domain")
	}
	return converted, quantity, nil
}
