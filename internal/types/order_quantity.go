package types

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	maxPostgresNumericIntegerDigits  = 131072
	maxPostgresNumericFractionDigits = 16383
)

// OptionalDecimal сохраняет различие между отсутствующим observation и явным нулём.
type OptionalDecimal struct {
	Value   decimal.Decimal
	Present bool
}

// ObservedDecimal сохраняет число как явное broker observation, включая явный ноль.
func ObservedDecimal(value decimal.Decimal) OptionalDecimal {
	return OptionalDecimal{Value: value, Present: true}
}

// QuantityFailure описывает безопасно передаваемую ошибку количества заявки.
// Raw broker payload намеренно не сохраняется.
type QuantityFailure struct {
	AccountID        string
	Source           string
	RequestID        string
	OrderID          string
	ExecID           string
	ResponseReceived bool
	Reason           string
}

func (e *QuantityFailure) Error() string {
	return fmt.Sprintf("invalid filled quantity from %s: %s", e.Source, e.Reason)
}

// ParseOptionalQuantity декодирует optional broker decimal и проверяет SQL NUMERIC domain.
func ParseOptionalQuantity(value *string, accountID, source string, responseReceived bool) (OptionalDecimal, error) {
	if value == nil || *value == "" {
		return OptionalDecimal{}, nil
	}
	parsed, err := decimal.NewFromString(*value)
	if err != nil {
		return OptionalDecimal{}, &QuantityFailure{AccountID: accountID, Source: source, ResponseReceived: responseReceived, Reason: "malformed decimal"}
	}
	if err := ValidateQuantityDomain(parsed); err != nil {
		return OptionalDecimal{}, &QuantityFailure{AccountID: accountID, Source: source, ResponseReceived: responseReceived, Reason: err.Error()}
	}
	return OptionalDecimal{Value: parsed, Present: true}, nil
}

// ValidateQuantityDomain проверяет non-negative PostgreSQL NUMERIC без typmod.
// Она работает по коэффициенту/exponent и не разворачивает exponent в строку.
func ValidateQuantityDomain(value decimal.Decimal) error {
	coefficient := value.Coefficient()
	if coefficient.Sign() < 0 {
		return fmt.Errorf("quantity must be non-negative")
	}
	if coefficient.Sign() == 0 {
		return nil
	}

	digits := new(big.Int).Abs(coefficient).String()
	exponent := int64(value.Exponent())
	trailingZeros := int64(len(digits) - len(strings.TrimRight(digits, "0")))
	digits = strings.TrimRight(digits, "0")
	exponent += trailingZeros

	integerDigits := int64(len(digits)) + exponent
	if integerDigits < 0 {
		integerDigits = 0
	}
	fractionDigits := -exponent
	if fractionDigits < 0 {
		fractionDigits = 0
	}
	if integerDigits > maxPostgresNumericIntegerDigits {
		return fmt.Errorf("quantity exceeds PostgreSQL NUMERIC integer precision")
	}
	if fractionDigits > maxPostgresNumericFractionDigits {
		return fmt.Errorf("quantity exceeds PostgreSQL NUMERIC fractional precision")
	}
	return nil
}
