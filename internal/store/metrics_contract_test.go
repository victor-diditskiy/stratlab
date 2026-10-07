package store

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNullableMetricScalarsPreserveNullAndZero(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
		out  any
	}{
		{name: "unknown float", in: NullableFloat64{}, want: "null", out: new(NullableFloat64)},
		{name: "zero float", in: Float64Value(0), want: "0", out: new(NullableFloat64)},
		{name: "unknown int", in: NullableInt{}, want: "null", out: new(NullableInt)},
		{name: "zero int", in: IntValue(0), want: "0", out: new(NullableInt)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.in)
			require.NoError(t, err)
			require.JSONEq(t, tt.want, string(encoded))
			require.NoError(t, json.Unmarshal(encoded, tt.out))
			switch got := tt.out.(type) {
			case *NullableFloat64:
				if tt.want == "null" {
					require.Nil(t, got.Value)
				} else {
					require.NotNil(t, got.Value)
					require.Zero(t, *got.Value)
				}
			case *NullableInt:
				if tt.want == "null" {
					require.Nil(t, got.Value)
				} else {
					require.NotNil(t, got.Value)
					require.Zero(t, *got.Value)
				}
			}
		})
	}
}

func TestMetricsContextJSONRoundTrip(t *testing.T) {
	from := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	zeroRate := 0.0
	capital := 100_000.0
	context := MetricsContext{
		Version:             MetricsContractV1,
		RiskFreeRate:        &zeroRate,
		StartCapital:        &capital,
		From:                &from,
		To:                  &to,
		Calendar:            &MetricCalendar{Dates: []time.Time{from, to}, Source: "test-fixture"},
		FactsPersisted:      true,
		InputOrderPersisted: true,
	}
	require.NoError(t, context.Validate())

	provenance := MetricsProvenance{
		"general.sharpe_ratio": {State: "unknown", Reason: MetricReasonUndefined},
	}
	input := TradingSystemExecution{MetricsContext: &context, MetricsProvenance: provenance}
	encoded, err := json.Marshal(input)
	require.NoError(t, err)

	var output TradingSystemExecution
	require.NoError(t, json.Unmarshal(encoded, &output))
	require.NotNil(t, output.MetricsContext)
	require.Equal(t, MetricsContractV1, output.MetricsContext.Version)
	require.NotNil(t, output.MetricsContext.RiskFreeRate)
	require.Zero(t, *output.MetricsContext.RiskFreeRate)
	require.Equal(t, []time.Time{from, to}, output.MetricsContext.Calendar.Dates)
	require.Equal(t, "test-fixture", output.MetricsContext.Calendar.Source)
	require.Equal(t, provenance, output.MetricsProvenance)
}

func TestMetricsContextValidateRejectsInvalidRange(t *testing.T) {
	rate, capital := 0.0, 100.0
	from := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, -1)
	err := (MetricsContext{Version: MetricsContractV1, RiskFreeRate: &rate, StartCapital: &capital, From: &from, To: &to}).Validate()
	require.Error(t, err)
}
