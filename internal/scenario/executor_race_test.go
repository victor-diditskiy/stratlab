package scenario

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

// =============================================================================
// RaceTestConfig — тестовый конфиг, воспроизводящий структуру FuturesUniversalClassicConfig
// Со всеми pointer-полями и scenario-тегами, входящими в IdempotencyKey
// =============================================================================

type RaceTestConfig struct {
	Version               string   `yaml:"version"`
	IdempotencyKey        []string `yaml:"idempotencyKey"`
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`
	EnableSavingExecution bool     `yaml:"enable_saving_execution"`
	InstrumentType        string   `yaml:"instrument_type"`

	FutureName            *string  `yaml:"future_name"`
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`
	AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"`

	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"`
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`

	StartWindowTime *int `yaml:"start_window_time" scenario:"name=start_window_time,type=int"`
	EndWindowTime   *int `yaml:"end_window_time" scenario:"name=end_window_time,type=int"`
	OpenDealTime    *int `yaml:"open_deal_time" scenario:"name=open_deal_time,type=int"`
	CloseDealTime   *int `yaml:"close_deal_time" scenario:"name=close_deal_time,type=int"`

	LongThreshold        float64 `yaml:"long_threshold" scenario:"name=long_threshold,type=float64"`
	ShortThreshold       float64 `yaml:"short_threshold" scenario:"name=short_threshold,type=float64"`
	ThresholdAlivePeriod int     `yaml:"threshold_alive_period" scenario:"name=threshold_alive_period,type=float64"`

	CloseBeforeWeekend bool     `yaml:"close_before_weekend" scenario:"name=close_before_weekend,type=bool"`
	TakeProfit         *float64 `yaml:"take_profit" scenario:"name=take_profit,type=float64"`
	StopLoss           *float64 `yaml:"stop_loss" scenario:"name=stop_loss,type=float64"`
}

// Clone — shallow copy, точно как FuturesUniversalClassicConfig.Clone() (баг!)
func (c *RaceTestConfig) Clone() *RaceTestConfig {
	return &RaceTestConfig{
		Version:               c.Version,
		IdempotencyKey:        c.IdempotencyKey,
		EnableSavingDeals:     c.EnableSavingDeals,
		EnableSavingExecution: c.EnableSavingExecution,
		InstrumentType:        c.InstrumentType,

		FutureName:            c.FutureName,
		StartCapital:          c.StartCapital,
		AbsoluteCommission:    c.AbsoluteCommission,
		AllocationPerPosition: c.AllocationPerPosition,

		DateFrom: c.DateFrom,
		DateTo:   c.DateTo,

		StartWindowTime: c.StartWindowTime,
		EndWindowTime:   c.EndWindowTime,
		OpenDealTime:    c.OpenDealTime,
		CloseDealTime:   c.CloseDealTime,

		LongThreshold:        c.LongThreshold,
		ShortThreshold:       c.ShortThreshold,
		ThresholdAlivePeriod: c.ThresholdAlivePeriod,

		CloseBeforeWeekend: c.CloseBeforeWeekend,
		TakeProfit:         c.TakeProfit,
		StopLoss:           c.StopLoss,
	}
}

// GenerateKey — как FuturesUniversalClassicConfig.GenerateKey()
func (c *RaceTestConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}
	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string
	params := make(map[string]interface{}, len(c.IdempotencyKey))
	for _, key := range c.IdempotencyKey {
		value, err := raceGetFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)

		untypedValue, err := raceGetFieldValueV2(c, key)
		if err != nil {
			return "", nil, err
		}
		params[key] = untypedValue
	}
	return strings.Join(parts, ";"), params, nil
}

// =============================================================================
// Рефлективные помощники — копия логики из trading_system/ts_config.go
// =============================================================================

func raceGetFieldValue(obj interface{}, fieldPath string) (string, error) {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields := strings.Split(fieldPath, ".")
	for _, field := range fields {
		if val.Kind() != reflect.Struct {
			return "", fmt.Errorf("field %s is not a struct", fieldPath)
		}
		fieldVal := raceFindFieldByYamlTag(val, field)
		if !fieldVal.IsValid() {
			return "", fmt.Errorf("field %s not found", field)
		}
		val = fieldVal
	}
	return raceFormatValue(val), nil
}

func raceGetFieldValueV2(obj interface{}, fieldPath string) (interface{}, error) {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields := strings.Split(fieldPath, ".")
	for _, field := range fields {
		if val.Kind() != reflect.Struct {
			return "", fmt.Errorf("field %s is not a struct", fieldPath)
		}
		fieldVal := raceFindFieldByYamlTag(val, field)
		if !fieldVal.IsValid() {
			return "", fmt.Errorf("field %s not found", field)
		}
		val = fieldVal
	}
	return raceFormatValueV2(val), nil
}

func raceFindFieldByYamlTag(v reflect.Value, tag string) reflect.Value {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		if yamlTag == tag {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}

func raceFormatValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", v.Int())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%v", v.Float())
	case reflect.Bool:
		return fmt.Sprintf("%t", v.Bool())
	case reflect.Ptr:
		if v.IsNil() {
			return "null"
		}
		return raceFormatValue(v.Elem())
	default:
		return fmt.Sprintf("%v", v)
	}
}

func raceFormatValueV2(v reflect.Value) interface{} {
	switch v.Kind() {
	case reflect.String:
		intV, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return v.String()
		}
		return intV
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Bool:
		return v.Bool()
	case reflect.Ptr:
		if v.IsNil() {
			return nil
		}
		return raceFormatValueV2(v.Elem())
	default:
		return fmt.Sprintf("%v", v)
	}
}

// =============================================================================
// mockTradingSystemRace — мок TradingSystem с shallow Clone (как FuturesUniversalClassicTS)
// =============================================================================

type mockTradingSystemRace struct {
	name   trading_system.TradingSystemName
	config *RaceTestConfig
}

func newMockTradingSystemRace(config *RaceTestConfig) *mockTradingSystemRace {
	return &mockTradingSystemRace{
		name:   "RaceTestTS",
		config: config,
	}
}

func (m *mockTradingSystemRace) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	return []*deals.Deal{}, "", nil
}

func (m *mockTradingSystemRace) Name() trading_system.TradingSystemName {
	return m.name
}

func (m *mockTradingSystemRace) ApplyConfig(config interface{}) error {
	cfg, ok := config.(*RaceTestConfig)
	if !ok {
		return fmt.Errorf("invalid config type: %T", config)
	}
	m.config = cfg
	return nil
}

func (m *mockTradingSystemRace) GetConfig() interface{} {
	return m.config
}

func (m *mockTradingSystemRace) LoadConfig(path string) (interface{}, error) {
	return nil, fmt.Errorf("not implemented")
}

func (m *mockTradingSystemRace) ShouldSaveDeals() bool {
	return false
}

func (m *mockTradingSystemRace) ShouldSaveExecution() bool {
	return true
}

// Clone — shallow clone, как FuturesUniversalClassicTS.Clone() (баг)
func (m *mockTradingSystemRace) Clone() trading_system.TradingSystem {
	return &mockTradingSystemRace{
		name:   m.name,
		config: m.config.Clone(), // shallow copy — pointer fields SHARED
	}
}

// =============================================================================
// mockTSExecutorRace — перехватывает ts и проверяет idempotencyKey
// =============================================================================

type expectedCombination struct {
	code   string
	params map[string]any
}

type mockTSExecutorRace struct {
	mu                sync.Mutex
	executed          map[string]int64
	failures          []string
	expectedByCode    map[string]expectedCombination
	totalCombinations int64
}

func newMockTSExecutorRace() *mockTSExecutorRace {
	return &mockTSExecutorRace{
		executed:       make(map[string]int64),
		expectedByCode: make(map[string]expectedCombination),
	}
}

func (m *mockTSExecutorRace) registerCombination(combo Combination) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expectedByCode[combo.Code] = expectedCombination{
		code:   combo.Code,
		params: combo.Params,
	}
}

func (m *mockTSExecutorRace) Execute(ctx context.Context, ts trading_system.TradingSystem) (*trading_system.ExecutionResult, error) {
	config := ts.GetConfig()
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	retriever, ok := config.(trading_system.IdempotencyKeyRetriever)
	if !ok {
		return nil, fmt.Errorf("config does not implement IdempotencyKeyRetriever")
	}

	key, params, err := retriever.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("GenerateKey failed: %w", err)
	}

	m.mu.Lock()

	// Пытаемся найти матчинг по params
	if len(params) > 0 {
		var matched *expectedCombination
		for _, ec := range m.expectedByCode {
			match := true
			for k, v := range ec.params {
				expectedVal, ok := params[k]
				if !ok {
					match = false
					break
				}
				ef, okE := raceToFloat64(v)
				pf, okP := raceToFloat64(expectedVal)
				if okE && okP {
					if ef != pf {
						match = false
						break
					}
				} else if v != expectedVal {
					match = false
					break
				}
			}
			if match {
				matched = &ec
				break
			}
		}

		if matched != nil {
			m.executed[matched.code]++

			// Верификация: все params из комбинации должны совпадать с key params
			for k, expectedV := range matched.params {
				actualV, ok := params[k]
				if !ok {
					fail := fmt.Sprintf("KEY MISMATCH: param %q missing from key for combo %q (key=%q)",
						k, matched.code, key)
					m.failures = append(m.failures, fail)
					continue
				}
				ef, okEf := raceToFloat64(expectedV)
				pf, okPf := raceToFloat64(actualV)
				if okEf && okPf {
					if ef != pf {
						fail := fmt.Sprintf("VALUE MISMATCH: param %q = %v (expected %v) for combo %q (key=%q)",
							k, actualV, expectedV, matched.code, key)
						m.failures = append(m.failures, fail)
					}
				}
			}
		}
	}

	m.mu.Unlock()
	atomic.AddInt64(&m.totalCombinations, 1)

	return &trading_system.ExecutionResult{
		Execution: &store.TradingSystemExecution{
			IdempotencyKey: key,
			Parameters:     params,
		},
		IsSkipped: false,
	}, nil
}

func (m *mockTSExecutorRace) getFailures() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]string, len(m.failures))
	copy(result, m.failures)
	return result
}

func raceToFloat64(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case float32:
		return float64(val), true
	default:
		return 0, false
	}
}

// =============================================================================
// ТЕСТЫ
// =============================================================================

func TestExecutor_ParallelIdempotencyKeyRace(t *testing.T) {
	tsFactories = make(map[string]tsFactoryFunc)

	startCapital := 1000000.0
	allocationPerPosition := 0.25
	absCommission := 1.0
	dateFrom := raceParseTime("2024-06-01")
	dateTo := raceParseTime("2024-12-31")
	startWin := 570
	endWin := 600
	openDeal := 630
	closeDeal := 1020
	takeProfit := 0.05
	stopLoss := -0.03

	baseConfig := &RaceTestConfig{
		Version:               "1",
		IdempotencyKey:        []string{"start_capital", "allocation_per_position", "long_threshold", "short_threshold", "take_profit", "stop_loss"},
		EnableSavingDeals:     true,
		EnableSavingExecution: true,
		InstrumentType:        "CNY",

		StartCapital:          &startCapital,
		AllocationPerPosition: &allocationPerPosition,
		AbsoluteCommission:    &absCommission,

		DateFrom: &dateFrom,
		DateTo:   &dateTo,

		StartWindowTime: &startWin,
		EndWindowTime:   &endWin,
		OpenDealTime:    &openDeal,
		CloseDealTime:   &closeDeal,

		LongThreshold:  0.001,
		ShortThreshold: -0.001,

		TakeProfit: &takeProfit,
		StopLoss:   &stopLoss,
	}

	mockTS := newMockTradingSystemRace(baseConfig)
	tsFactory := tsfactory.NewFactory(mockTS)
	mockExec := newMockTSExecutorRace()

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExec, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description:        "RaceConditionTest",
		CombinationWorkers: 4,
		PriceCache:         nil,
		DateFrom:           "2024-06-01",
		DateTo:             "2024-12-31",
		Scenarios: []Scenario{
			{
				Name:          "race_test",
				Status:        StatusEnabled,
				TradingSystem: "RaceTestTS",
				Parameters: []Parameter{
					{
						Name:        "start_capital",
						Progression: ProgressionAddition,
						Factor:      100000,
						StartValue:  1000000,
						Iterations:  5,
					},
					{
						Name:        "allocation_per_position",
						Progression: ProgressionAddition,
						Factor:      0.05,
						StartValue:  0.20,
						Iterations:  4,
					},
					{
						Name:        "long_threshold",
						Progression: ProgressionAddition,
						Factor:      0.0005,
						StartValue:  0.001,
						Iterations:  3,
					},
					{
						Name:        "short_threshold",
						Progression: ProgressionAddition,
						Factor:      -0.0005,
						StartValue:  -0.001,
						Iterations:  3,
					},
				},
			},
		},
	}

	combinations := BuildCombinationsWithValues(config.Scenarios[0].Parameters)
	for _, combo := range combinations {
		mockExec.registerCombination(combo)
	}
	t.Logf("Total combinations: %d", len(combinations))

	err := executor.Execute(context.Background(), config)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	failures := mockExec.getFailures()
	if len(failures) > 0 {
		for _, f := range failures {
			t.Errorf("DIVERGENCE: %s", f)
		}
		t.Fatalf("Detected %d idempotencyKey divergences!", len(failures))
	}
}

func TestParallelIdempotencyKeyRace_MultipleRounds(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping long race test in short mode")
	}

	tsFactories = make(map[string]tsFactoryFunc)
	rounds := 10

	for round := 0; round < rounds; round++ {
		t.Run(fmt.Sprintf("Round-%d", round), func(t *testing.T) {
			t.Parallel()

			startCapital := 1000000.0
			allocationPerPosition := 0.25
			dateFrom := raceParseTime("2024-06-01")
			dateTo := raceParseTime("2024-12-31")
			startWin := 570
			endWin := 600
			openDeal := 630
			closeDeal := 1020
			takeProfit := 0.05
			stopLoss := -0.03

			baseConfig := &RaceTestConfig{
				Version:               "1",
				IdempotencyKey:        []string{"start_capital", "allocation_per_position", "long_threshold", "short_threshold", "take_profit", "stop_loss"},
				EnableSavingDeals:     true,
				EnableSavingExecution: true,
				InstrumentType:        "CNY",
				StartCapital:          &startCapital,
				AllocationPerPosition: &allocationPerPosition,
				DateFrom:              &dateFrom,
				DateTo:                &dateTo,
				StartWindowTime:       &startWin,
				EndWindowTime:         &endWin,
				OpenDealTime:          &openDeal,
				CloseDealTime:         &closeDeal,
				LongThreshold:         0.001,
				ShortThreshold:        -0.001,
				TakeProfit:            &takeProfit,
				StopLoss:              &stopLoss,
			}

			mockTS := newMockTradingSystemRace(baseConfig)
			tsFactory := tsfactory.NewFactory(mockTS)
			mockExec := newMockTSExecutorRace()

			executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExec, tsFactory)
			executor.SetEnablePriceCache(false)

			config := &ScenarioConfig{
				Description:        fmt.Sprintf("RaceRound-%d", round),
				CombinationWorkers: 8,
				PriceCache:         nil,
				DateFrom:           "2024-06-01",
				DateTo:             "2024-12-31",
				Scenarios: []Scenario{
					{
						Name:          "race_test",
						Status:        StatusEnabled,
						TradingSystem: "RaceTestTS",
						Parameters: []Parameter{
							{
								Name:        "start_capital",
								Progression: ProgressionAddition,
								Factor:      50000,
								StartValue:  1000000,
								Iterations:  8,
							},
							{
								Name:        "allocation_per_position",
								Progression: ProgressionAddition,
								Factor:      0.05,
								StartValue:  0.20,
								Iterations:  6,
							},
							{
								Name:        "long_threshold",
								Progression: ProgressionAddition,
								Factor:      0.0005,
								StartValue:  0.001,
								Iterations:  5,
							},
							{
								Name:        "short_threshold",
								Progression: ProgressionAddition,
								Factor:      -0.0005,
								StartValue:  -0.001,
								Iterations:  5,
							},
						},
					},
				},
			}

			combinations := BuildCombinationsWithValues(config.Scenarios[0].Parameters)
			for _, combo := range combinations {
				mockExec.registerCombination(combo)
			}

			err := executor.Execute(context.Background(), config)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			failures := mockExec.getFailures()
			if len(failures) > 0 {
				for _, f := range failures {
					t.Errorf("Round %d FAILURE: %s", round, f)
				}
				t.Fatalf("Round %d: Detected %d idempotencyKey divergences!", round, len(failures))
			}
		})
	}
}

func TestParallelIdempotencyKey_Sanity(t *testing.T) {
	startCapital := 1500000.0
	cfg := &RaceTestConfig{
		Version:        "1",
		IdempotencyKey: []string{"start_capital", "instrument_type"},
		StartCapital:   &startCapital,
		InstrumentType: "CNY",
	}

	key, params, err := cfg.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey error: %v", err)
	}

	// Go's %v for float64 uses scientific notation for large numbers: 1500000 -> 1.5e+06
	// Real FuturesUniversalClassicConfig.GenerateKey() has the same behavior (formatValue uses %v too)
	expectedKey := "start_capital=1.5e+06;instrument_type=CNY"
	if key != expectedKey {
		t.Errorf("Expected key %q, got %q", expectedKey, key)
		t.Logf("NOTE: Go %%v formats large floats as scientific notation (1.5e+06)")
	}
	if v, _ := raceToFloat64(params["start_capital"]); v != 1500000.0 {
		t.Errorf("Expected start_capital=1500000, got %v", params["start_capital"])
	}
	if params["instrument_type"] != "CNY" {
		t.Errorf("Expected instrument_type=CNY, got %v", params["instrument_type"])
	}
}

func TestParallelIdempotencyKey_CloneDoesNotSharePointers(t *testing.T) {
	origStartCapital := 1000000.0
	orig := &RaceTestConfig{
		IdempotencyKey: []string{"start_capital"},
		StartCapital:   &origStartCapital,
	}

	cloned, err := CloneConfig(orig)
	if err != nil {
		t.Fatalf("CloneConfig error: %v", err)
	}
	clonedCfg := cloned.(*RaceTestConfig)

	err = ApplyParams(clonedCfg, map[string]any{"start_capital": 2000000.0})
	if err != nil {
		t.Fatalf("ApplyParams error: %v", err)
	}

	if *orig.StartCapital != 1000000.0 {
		t.Errorf("Original StartCapital changed to %f (should be 1000000)!", *orig.StartCapital)
	}
	if *clonedCfg.StartCapital != 2000000.0 {
		t.Errorf("Cloned StartCapital should be 2000000, got %f", *clonedCfg.StartCapital)
	}
}

// =============================================================================
// Утилиты
// =============================================================================

func raceParseTime(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func init() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)
}
