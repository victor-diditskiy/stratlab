package store

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// MetricsContractVersion identifies the formulas and units used for a report.
type MetricsContractVersion string

const MetricsContractV1 MetricsContractVersion = "t67-v1"

// MetricAvailabilityReason explains why a metric has no canonical value.
type MetricAvailabilityReason string

const (
	MetricReasonUndefined            MetricAvailabilityReason = "mathematically_undefined"
	MetricReasonMissingInput         MetricAvailabilityReason = "missing_input"
	MetricReasonMissingProvenance    MetricAvailabilityReason = "missing_provenance"
	MetricReasonFactsNotPersisted    MetricAvailabilityReason = "facts_not_persisted"
	MetricReasonInsufficientEvidence MetricAvailabilityReason = "insufficient_evidence"
)

// NullableFloat64 serializes as a JSON number or null while preserving explicit zero.
type NullableFloat64 struct {
	Value *float64 `json:"-"`
}

func Float64Value(value float64) NullableFloat64 { return NullableFloat64{Value: &value} }

func (v NullableFloat64) MarshalJSON() ([]byte, error) {
	if v.Value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(*v.Value)
}

func (v *NullableFloat64) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		v.Value = nil
		return nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("decode nullable float64: %w", err)
	}
	v.Value = &value
	return nil
}

// NullableInt serializes as an integer or null while preserving explicit zero.
type NullableInt struct {
	Value *int `json:"-"`
}

func IntValue(value int) NullableInt { return NullableInt{Value: &value} }

func (v NullableInt) MarshalJSON() ([]byte, error) {
	if v.Value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(*v.Value)
}

func (v *NullableInt) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		v.Value = nil
		return nil
	}
	var value int
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("decode nullable int: %w", err)
	}
	v.Value = &value
	return nil
}

// MetricCalendar records the exact dates used by calculations and their source.
type MetricCalendar struct {
	Dates  []time.Time `json:"dates"`
	Source string      `json:"source"`
}

// MetricsContext is the immutable input snapshot needed to reproduce a result.
// Pointer fields distinguish missing values from explicitly configured zeroes.
type MetricsContext struct {
	Version             MetricsContractVersion `json:"metrics_contract_version"`
	RiskFreeRate        *float64               `json:"risk_free_rate,omitempty"`
	StartCapital        *float64               `json:"start_capital,omitempty"`
	From                *time.Time             `json:"from,omitempty"`
	To                  *time.Time             `json:"to,omitempty"`
	Calendar            *MetricCalendar        `json:"calendar,omitempty"`
	FactsPersisted      bool                   `json:"facts_persisted"`
	InputOrderPersisted bool                   `json:"input_order_persisted"`
}

// MetricProvenance describes one stored metric without embedding semantics in its value.
type MetricProvenance struct {
	State    string                   `json:"state"`
	Source   string                   `json:"source,omitempty"`
	Reason   MetricAvailabilityReason `json:"reason,omitempty"`
	Evidence string                   `json:"evidence,omitempty"`
}

// MetricsProvenance uses canonical field keys such as "general.sharpe_ratio".
type MetricsProvenance map[string]MetricProvenance

// Validate checks the structural invariants shared by metric-context consumers.
func (c MetricsContext) Validate() error {
	if c.Version == "" {
		return fmt.Errorf("metrics contract version is required")
	}
	if c.RiskFreeRate == nil || math.IsNaN(*c.RiskFreeRate) || math.IsInf(*c.RiskFreeRate, 0) || *c.RiskFreeRate <= -1 {
		return fmt.Errorf("metrics context risk_free_rate must be finite and greater than -1")
	}
	if c.StartCapital == nil || math.IsNaN(*c.StartCapital) || math.IsInf(*c.StartCapital, 0) || *c.StartCapital <= 0 {
		return fmt.Errorf("metrics context start_capital must be finite and greater than 0")
	}
	if c.From == nil || c.To == nil {
		return fmt.Errorf("metrics context from and to dates are required")
	}
	if c.Calendar != nil && c.Calendar.Source == "" {
		return fmt.Errorf("metric calendar source is required when calendar is present")
	}
	if !c.To.After(*c.From) {
		return fmt.Errorf("metrics context to date must be after from date")
	}
	return nil
}
