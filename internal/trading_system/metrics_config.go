package trading_system

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// ComputeResultFingerprint вычисляет identity из конфига, входного контекста и
// identities источников. Календарь и вычисленные факты принадлежат первому результату.
func ComputeResultFingerprint(config interface{}, _ map[string]interface{}, metricContext ReportMetricContext, inputs []*store.TradingSystemExecution) (string, error) {
	effectiveConfig, err := effectiveResultConfig(config)
	if err != nil {
		return "", err
	}
	metricContext.Calendar = nil
	metricContext.FactsPersisted = false
	metricContext.InputOrderPersisted = false
	if metricContext.From != nil {
		from := metricContext.From.UTC()
		metricContext.From = &from
	}
	if metricContext.To != nil {
		to := metricContext.To.UTC()
		metricContext.To = &to
	}
	inputIdentity := make([]map[string]interface{}, 0, len(inputs))
	for _, execution := range inputs {
		if execution == nil {
			return "", fmt.Errorf("input execution snapshot contains nil")
		}
		inputIdentity = append(inputIdentity, map[string]interface{}{
			"id": execution.ID, "ts_name": execution.TSName, "idempotency_key": execution.IdempotencyKey,
			"result_fingerprint": execution.ResultFingerprint, "from": execution.FromDate.UTC(),
			"to":         execution.ToDate.UTC(),
			"parameters": execution.Parameters, "metrics_contract_version": execution.MetricsContractVersion,
		})
	}
	payload := struct {
		Config  interface{}              `json:"config"`
		Context ReportMetricContext      `json:"context"`
		Inputs  []map[string]interface{} `json:"inputs"`
	}{effectiveConfig, metricContext, inputIdentity}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode result fingerprint inputs: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

// effectiveResultConfig включает все поля расчёта, даже не выбранные GenerateKey.
// Parameters остаётся результатом GenerateKey для persistence; набор выбранных
// меток и флаги сохранения не меняют математическую identity.
func effectiveResultConfig(config interface{}) (map[string]interface{}, error) {
	if c, ok := config.(*FuturesSimpleConfig); ok {
		config = c.Normalized()
	}
	value := reflect.ValueOf(config)
	for value.IsValid() && value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return nil, fmt.Errorf("result config is nil")
		}
		value = value.Elem()
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("result config must be a struct, got %T", config)
	}
	result := make(map[string]interface{}, value.NumField())
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		name := strings.Split(field.Tag.Get("yaml"), ",")[0]
		if name == "" {
			name = field.Name
		}
		switch name {
		case "-", "idempotencyKey", "idempotency_key", "label", "name", "description",
			"enable_saving_deals", "enable_saving_execution":
			continue
		}
		item := value.Field(i).Interface()
		switch date := item.(type) {
		case time.Time:
			item = date.UTC()
		case *time.Time:
			if date != nil {
				item = date.UTC()
			}
		}
		result[name] = item
	}
	// Старые конфиги без фильтра сохраняют прежний набор расчётных параметров и fingerprint.
	if cfg, ok := config.(*FuturesSimpleConfig); ok && cfg.OpenFilter == "" {
		delete(result, "open_filter")
		delete(result, "filter_window")
		delete(result, "filter_ma")
	}

	return result, nil
}

// MetricsConfigValues is the typed, key-independent subset used by report metrics.
type MetricsConfigValues struct {
	RiskFreeRate *float64
	StartCapital *float64
	From         *time.Time
	To           *time.Time
}

// MetricsConfigSource is implemented by every supported execution config.
type MetricsConfigSource interface {
	ReportMetricsConfig() MetricsConfigValues
}

// AdaptMetricsConfig validates and snapshots report inputs independently of GenerateKey.
func AdaptMetricsConfig(source MetricsConfigSource) (ReportMetricContext, error) {
	if source == nil {
		return ReportMetricContext{}, fmt.Errorf("metrics config is nil")
	}
	values := source.ReportMetricsConfig()
	if values.RiskFreeRate == nil {
		return ReportMetricContext{}, fmt.Errorf("risk_free_rate is required")
	}
	if values.StartCapital == nil || math.IsNaN(*values.StartCapital) || math.IsInf(*values.StartCapital, 0) || *values.StartCapital <= 0 {
		return ReportMetricContext{}, fmt.Errorf("start_capital must be finite and greater than 0")
	}
	if values.From == nil || values.To == nil || !values.To.After(*values.From) {
		return ReportMetricContext{}, fmt.Errorf("from and to dates are required and to must be after from")
	}
	rate := *values.RiskFreeRate
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= -1 {
		return ReportMetricContext{}, fmt.Errorf("risk_free_rate must be finite and greater than -1")
	}
	context := ReportMetricContext{
		Version:      store.MetricsContractV1,
		RiskFreeRate: &rate,
		StartCapital: cloneFloat(values.StartCapital),
		From:         cloneTime(values.From),
		To:           cloneTime(values.To),
	}
	if err := context.Validate(); err != nil {
		return ReportMetricContext{}, err
	}
	return context, nil
}

func cloneFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func metricConfigValues(rate, capital *float64, from, to *time.Time) MetricsConfigValues {
	return MetricsConfigValues{RiskFreeRate: rate, StartCapital: capital, From: from, To: to}
}

func (c *SimpleConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	return metricConfigValues(c.RiskFreeRate, c.StartCapital, c.DateFrom, c.DateTo)
}

func (c *MomentumConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	return metricConfigValues(c.RiskFreeRate, c.StartCapital, c.DateFrom, c.DateTo)
}

func (c *DivFarmingConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	from, to := c.DateFrom, c.DateTo
	return metricConfigValues(c.RiskFreeRate, c.StartCapital, &from, &to)
}

func (c *DivFarmingLongConfig) ReportMetricsConfig() MetricsConfigValues {
	return (*DivFarmingConfig)(c).ReportMetricsConfig()
}

func (c *DivFarmingMomentumConfig) ReportMetricsConfig() MetricsConfigValues {
	return (*DivFarmingConfig)(c).ReportMetricsConfig()
}

func (c *FuturesUniversalClassicConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	capital := c.StartCapital
	return metricConfigValues(c.RiskFreeRate, &capital, c.DateFrom, c.DateTo)
}

func (c *FuturesSimpleConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	capital := c.StartCapital
	return metricConfigValues(c.RiskFreeRate, &capital, c.DateFrom, c.DateTo)
}

func (c *FuturesRTCConfig) ReportMetricsConfig() MetricsConfigValues {
	return (*FuturesUniversalClassicConfig)(c).ReportMetricsConfig()
}

func (c *FundIndexConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	return metricConfigValues(c.RiskFreeRate, c.StartCapital, c.DateFrom, c.DateTo)
}

func (c *TrendCheckConfig) ReportMetricsConfig() MetricsConfigValues {
	if c == nil {
		return MetricsConfigValues{}
	}
	return metricConfigValues(c.RiskFreeRate, c.StartCapital, c.DateFrom, c.DateTo)
}

func (c *SimpleTrendConfig) ReportMetricsConfig() MetricsConfigValues {
	return (*TrendCheckConfig)(c).ReportMetricsConfig()
}

func (c *FilteredTrendV1Config) ReportMetricsConfig() MetricsConfigValues {
	return (*TrendCheckConfig)(c).ReportMetricsConfig()
}
