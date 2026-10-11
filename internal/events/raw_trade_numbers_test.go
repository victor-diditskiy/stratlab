package events

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRawTradeNumbersPreserveInvalidEvidence(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		value  RawTradeNumber
		reason string
	}{
		{"missing", RawTradeNumber{}, "missing"},
		{"empty", RawTradeNumber{Present: true}, "empty"},
		{"invalid", RawTradeNumber{Present: true, Text: "bad"}, "invalid"},
		{"negative", RawTradeNumber{Present: true, Text: "-1"}, "non-negative"},
		{"integer_overflow", RawTradeNumber{Present: true, Text: "1e131072"}, "integer precision"},
		{"fraction_overflow", RawTradeNumber{Present: true, Text: "1e-16384"}, "fraction"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(tc.value)
			require.NoError(t, err)
			var restored RawTradeNumber
			require.NoError(t, json.Unmarshal(data, &restored))
			require.Equal(t, tc.value, restored)
			_, err = restored.Decimal()
			require.ErrorContains(t, err, tc.reason)
		})
	}
}

func TestRawTradeNumbersExactAndLegacyBoundary(t *testing.T) {
	t.Parallel()
	raw := RawTradeNumbers{Price: RawTradeNumber{Present: true, Text: "9007199254740993.01"}, Quantity: RawTradeNumber{Present: true, Text: "0.000000000000000001"}}
	value, err := raw.Price.Decimal()
	require.NoError(t, err)
	require.Equal(t, "9007199254740993.01", value.String())
	_, quantity, err := raw.LegacyValues()
	require.NoError(t, err)
	require.Equal(t, "0.000000000000000001", quantity.String())
	raw.Price.Text = "1e400"
	_, err = raw.Price.Decimal()
	require.NoError(t, err)
	_, _, err = raw.LegacyValues()
	require.ErrorContains(t, err, "finite float64")
	zero, err := (RawTradeNumber{Present: true, Text: "0"}).Decimal()
	require.NoError(t, err)
	require.True(t, zero.IsZero())
}
