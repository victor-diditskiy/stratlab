package types

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestT58QuantityOptionalPresenceAndValidation(t *testing.T) {
	for _, input := range []*string{nil, stringPointer("")} {
		got, err := ParseOptionalQuantity(input, "acct", "test", false)
		require.NoError(t, err)
		require.False(t, got.Present)
	}

	for _, raw := range []string{"0", "-0", "0e2147483647", "0.5", "1.25", "1.000"} {
		got, err := ParseOptionalQuantity(&raw, "acct", "test", true)
		require.NoError(t, err, raw)
		require.True(t, got.Present, raw)
	}

	for _, raw := range []string{"bad", "1..5", "-0.01", "1e131072", "1e-16384", "1e2147483647", "1e-2147483648", "1e999999999999999999999999999999"} {
		_, err := ParseOptionalQuantity(&raw, "acct", "test", true)
		var failure *QuantityFailure
		require.ErrorAs(t, err, &failure, raw)
		require.Equal(t, "acct", failure.AccountID)
		require.Equal(t, "test", failure.Source)
		require.True(t, failure.ResponseReceived)
		require.NotContains(t, failure.Error(), raw)
	}
}

func TestT58QuantityNumericDomainBoundaries(t *testing.T) {
	valid := []string{
		strings.Repeat("9", maxPostgresNumericIntegerDigits),
		"1e131071",
		"1e-16383",
		"0." + strings.Repeat("0", maxPostgresNumericFractionDigits-1) + "1",
		strings.Repeat("9", maxPostgresNumericIntegerDigits) + "." + strings.Repeat("9", maxPostgresNumericFractionDigits),
		"10e-16384", // эквивалентно допустимому 1e-16383
		"1.000",
		"0e2147483647",
	}
	for _, raw := range valid {
		value, err := decimal.NewFromString(raw)
		require.NoError(t, err, "parse %q", truncate(raw))
		require.NoError(t, ValidateQuantityDomain(value), "validate %q", truncate(raw))
	}

	invalid := []string{
		"1" + strings.Repeat("0", maxPostgresNumericIntegerDigits),
		"1e131072",
		"1e-16384",
		"0." + strings.Repeat("0", maxPostgresNumericFractionDigits) + "1",
	}
	for _, raw := range invalid {
		value, err := decimal.NewFromString(raw)
		require.NoError(t, err, "parse %q", truncate(raw))
		require.Error(t, ValidateQuantityDomain(value), "validate %q", truncate(raw))
	}
}

func stringPointer(value string) *string { return &value }

func truncate(value string) string {
	if len(value) <= 40 {
		return value
	}
	return value[:20] + "..." + value[len(value)-10:]
}
