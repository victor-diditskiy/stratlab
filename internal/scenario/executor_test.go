package scenario

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

func TestExecutor_Execute_NoEnabledScenarios(t *testing.T) {
	// Очищаем фабрики перед тестом
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{Name: "test", Status: StatusDisabled}, // disabled
		},
	}

	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Error("Expected error for no enabled scenarios")
	}
	if err.Error() != "no enabled scenarios" {
		t.Errorf("Expected 'no enabled scenarios', got %v", err)
	}
}

func TestExecutor_Execute_UnregisteredTradingSystem(t *testing.T) {
	// Очищаем фабрики перед тестом
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	executor.SetEnablePriceCache(false) // отключаем prewarm, чтобы не было nil pointer
	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "unknown_ts",
				Parameters:    []Parameter{},
			},
		},
	}

	// Не регистрируем фабрику - ожидаем ошибку
	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Error("Expected error, got nil")
	}
	//nolint: gocritic // Проверяем что ошибка содержит ключевую фразу
	if err != nil && !strings.Contains(err.Error(), "not found trading system unknown_ts") {
		t.Errorf("Expected 'not found trading system unknown_ts', got %v", err)
	}
}

func TestSetPriceCacheWorkers(t *testing.T) {
	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)

	// Тест установки положительного значения
	executor.SetPriceCacheWorkers(10)
	if executor.priceCacheWorkers != 10 {
		t.Errorf("Expected 10, got %d", executor.priceCacheWorkers)
	}

	// Тест игнорирования нулевого значения
	executor.SetPriceCacheWorkers(0)
	if executor.priceCacheWorkers != 10 {
		t.Errorf("Expected 10 (unchanged), got %d", executor.priceCacheWorkers)
	}

	// Тест игнорирования отрицательного значения
	executor.SetPriceCacheWorkers(-5)
	if executor.priceCacheWorkers != 10 {
		t.Errorf("Expected 10 (unchanged), got %d", executor.priceCacheWorkers)
	}
}

func TestExecuteWithPeriod(t *testing.T) {
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{Name: "test", Status: StatusDisabled},
		},
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	err := executor.ExecuteWithPeriod(context.Background(), config, from, to)
	if err == nil {
		t.Error("Expected error for no enabled scenarios")
	}
}

func TestExecute_InvalidDateFrom(t *testing.T) {
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		DateFrom:    "invalid-date",
		Scenarios: []Scenario{
			{Name: "test", Status: StatusDisabled},
		},
	}

	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Error("Expected error for invalid date")
	}
	if !strings.Contains(err.Error(), "failed to parse date_from") {
		t.Errorf("Expected date_from parse error, got %v", err)
	}
}

func TestExecute_InvalidDateTo(t *testing.T) {
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		DateTo:      "invalid-date",
		Scenarios: []Scenario{
			{Name: "test", Status: StatusDisabled},
		},
	}

	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Error("Expected error for invalid date")
	}
	if !strings.Contains(err.Error(), "failed to parse date_to") {
		t.Errorf("Expected date_to parse error, got %v", err)
	}
}

func TestRegisterTradingSystem(t *testing.T) {
	// Очищаем фабрики перед тестом
	tsFactories = make(map[string]tsFactoryFunc)

	// Мок ТС
	mockTS := &mockTradingSystem{}
	RegisterTradingSystem("mock", func(baseConfig string) (trading_system.TradingSystem, error) {
		return mockTS, nil
	})

	factory, ok := tsFactories["mock"]
	if !ok {
		t.Fatal("Expected tsFactory to be registered")
	}

	ts, err := factory("test_config.yaml")
	if err != nil {
		t.Fatalf("Factory error: %v", err)
	}
	if ts != mockTS {
		t.Error("Expected mock TS to be returned")
	}
}

// mockTradingSystem - мок для TradingSystem
type mockTradingSystem struct {
	mockDeals []*deals.Deal
	mockErr   error
}

func (m *mockTradingSystem) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	return m.mockDeals, "", m.mockErr
}

func (m *mockTradingSystem) Name() trading_system.TradingSystemName {
	return "mock"
}

func (m *mockTradingSystem) ApplyConfig(config interface{}) error {
	return nil
}

func (m *mockTradingSystem) GetConfig() interface{} {
	return nil
}

func (m *mockTradingSystem) LoadConfig(path string) (interface{}, error) {
	return nil, nil
}

func (m *mockTradingSystem) ShouldSaveDeals() bool {
	return false
}

func (m *mockTradingSystem) ShouldSaveExecution() bool {
	return false
}

func (m *mockTradingSystem) Clone() trading_system.TradingSystem {
	return &mockTradingSystem{
		mockDeals: m.mockDeals,
		mockErr:   m.mockErr,
	}
}

// mockTSExecutor - мок для TSExecutorInterface
type mockTSExecutor struct {
	mockResult *trading_system.ExecutionResult
	mockErr    error
}

func (m *mockTSExecutor) Execute(ctx context.Context, ts trading_system.TradingSystem) (*trading_system.ExecutionResult, error) {
	return m.mockResult, m.mockErr
}

// mockTradingSystemWithConfigAndError - мок ТС с возможностью ошибки ApplyConfig
type mockTradingSystemWithConfigAndError struct {
	*mockTradingSystem
	mockConfig   interface{}
	applyErr     error
	executeDeals []*deals.Deal
	executeErr   error
}

func (m *mockTradingSystemWithConfigAndError) GetConfig() interface{} {
	return m.mockConfig
}

func (m *mockTradingSystemWithConfigAndError) ApplyConfig(cfg interface{}) error {
	return m.applyErr
}

func (m *mockTradingSystemWithConfigAndError) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	return m.executeDeals, "", m.executeErr
}

func TestExecutor_Execute_WithParamsError(t *testing.T) {
	// Создаем мок ТС, который возвращает конфиг с полем которое вызовет ошибку ApplyParams
	mockTS := &mockTradingSystemWithConfigAndError{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig: &struct {
			Field float64 `yaml:"field" scenario:"name=field,type=invalid_type"`
		}{},
	}

	tsFactory := tsfactory.NewFactory(mockTS)

	mockExecutor := &mockTSExecutor{
		mockResult: &trading_system.ExecutionResult{
			Execution: &store.TradingSystemExecution{
				IdempotencyKey: "test-key",
			},
			Deals: []*deals.Deal{},
		},
	}

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters:    []Parameter{{Name: "field", Type: ParameterTypeList, Values: []interface{}{1}}},
			},
		},
	}

	// Ошибка конфигурации комбинации должна дойти до caller.
	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Fatal("expected parameter application error")
	}
}

func TestExecutor_Execute_ApplyConfigError(t *testing.T) {
	// Создаем мок ТС, который возвращает ошибку при ApplyConfig
	mockTS := &mockTradingSystemWithConfigAndError{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig:        &TestTSConfig{},
		applyErr:          fmt.Errorf("config error"),
	}

	tsFactory := tsfactory.NewFactory(mockTS)

	mockExecutor := &mockTSExecutor{
		mockResult: &trading_system.ExecutionResult{
			Execution: &store.TradingSystemExecution{
				IdempotencyKey: "test-key",
			},
			Deals: []*deals.Deal{},
		},
	}

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters:    []Parameter{},
			},
		},
	}

	// Ошибка ApplyConfig должна дойти до caller.
	err := executor.Execute(context.Background(), config)
	if err == nil || !strings.Contains(err.Error(), "config error") {
		t.Fatalf("expected propagated config error, got %v", err)
	}
}

func TestExecutor_Execute_WithParameters(t *testing.T) {
	mockTS := &mockTradingSystemWithConfig{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig:        &TestTSConfig{},
	}

	tsFactory := tsfactory.NewFactory(mockTS)

	mockExecutor := &mockTSExecutor{
		mockResult: &trading_system.ExecutionResult{
			Execution: &store.TradingSystemExecution{
				IdempotencyKey: "test-key",
			},
			Deals: []*deals.Deal{},
		},
	}

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters: []Parameter{
					{
						Name:        "value",
						Progression: ProgressionAddition,
						Factor:      0.1,
						StartValue:  0.5,
						Iterations:  2,
					},
				},
			},
		},
	}

	err := executor.Execute(context.Background(), config)
	// Исполнитель не гарантирует уникальность idempotency key для каждой комбинации.
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestExecutor_Execute_TSExecutorError(t *testing.T) {
	mockTS := &mockTradingSystemWithConfig{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig:        &TestTSConfig{},
	}

	tsFactory := tsfactory.NewFactory(mockTS)

	mockExecutor := &mockTSExecutor{
		mockErr: fmt.Errorf("executor error"),
	}

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description:        "Test",
		CombinationWorkers: 2,
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters:    []Parameter{{Name: "value", Type: ParameterTypeList, Values: []interface{}{1, 2, 3}}},
			},
		},
	}

	// Параллельный worker path тоже должен вернуть ошибку, а не только залогировать её.
	err := executor.Execute(context.Background(), config)
	if err == nil || !strings.Contains(err.Error(), "executor error") {
		t.Fatalf("expected propagated tsExecutor error, got %v", err)
	}
}

type cancelScenarioExecutor struct {
	cancel context.CancelFunc
	calls  atomic.Int32
}

func (e *cancelScenarioExecutor) Execute(ctx context.Context, _ trading_system.TradingSystem) (*trading_system.ExecutionResult, error) {
	e.calls.Add(1)
	e.cancel()
	return nil, ctx.Err()
}

func TestExecutor_Execute_ParallelCancellationStopsScheduling(t *testing.T) {
	mockTS := &mockTradingSystemWithConfig{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig:        &TestTSConfig{},
	}
	ctx, cancel := context.WithCancel(context.Background())
	executorMock := &cancelScenarioExecutor{cancel: cancel}
	executor := NewExecutorWithTSExecutor(nil, nil, nil, executorMock, tsfactory.NewFactory(mockTS))
	executor.SetEnablePriceCache(false)
	values := make([]interface{}, 20)
	for i := range values {
		values[i] = i
	}
	err := executor.Execute(ctx, &ScenarioConfig{
		Description:        "cancellation",
		CombinationWorkers: 2,
		Scenarios: []Scenario{{Name: "cancel", Status: StatusEnabled, TradingSystem: "mock",
			Parameters: []Parameter{{Name: "value", Type: ParameterTypeList, Values: values}}}},
	})
	if err == nil {
		t.Fatal("expected cancellation to reach caller")
	}
	if calls := executorMock.calls.Load(); calls >= int32(len(values)) {
		t.Fatalf("cancellation did not stop scheduling: executed %d of %d combinations", calls, len(values))
	}
}

// mockTradingSystemWithNilConfig - мок ТС с nil конфигом
type mockTradingSystemWithNilConfig struct {
	*mockTradingSystem
}

func (m *mockTradingSystemWithNilConfig) GetConfig() interface{} {
	return nil
}

func TestExecutor_Execute_NilConfig(t *testing.T) {
	mockTS := &mockTradingSystemWithNilConfig{
		mockTradingSystem: &mockTradingSystem{},
	}

	tsFactory := tsfactory.NewFactory(mockTS)

	mockExecutor := &mockTSExecutor{
		mockResult: &trading_system.ExecutionResult{
			Execution: &store.TradingSystemExecution{
				IdempotencyKey: "test-key",
			},
			Deals: []*deals.Deal{},
		},
	}

	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters:    []Parameter{},
			},
		},
	}

	// Должен обработать nil config без паники
	err := executor.Execute(context.Background(), config)
	if err != nil {
		t.Logf("Error (expected): %v", err)
	}
}

func TestExecutor_Execute_Success(t *testing.T) {
	// Создаем мок ТС с конфигом
	mockTS := &mockTradingSystemWithConfig{
		mockTradingSystem: &mockTradingSystem{},
		mockConfig:        &TestTSConfig{},
	}

	// Создаем factory и добавляем TS
	tsFactory := tsfactory.NewFactory(mockTS)

	// Создаем мок executor
	mockExecutor := &mockTSExecutor{
		mockResult: &trading_system.ExecutionResult{
			Execution: &store.TradingSystemExecution{
				IdempotencyKey: "test-key",
			},
			Deals: []*deals.Deal{},
		},
	}

	// Создаем executor с factory
	executor := NewExecutorWithTSExecutor(nil, nil, nil, mockExecutor, tsFactory)
	executor.SetEnablePriceCache(false)

	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "mock",
				Parameters:    []Parameter{},
			},
		},
	}

	err := executor.Execute(context.Background(), config)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestExecute_InvalidDateFormat(t *testing.T) {
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutorWithTSExecutor(nil, nil, nil, nil, nil)
	executor.SetEnablePriceCache(false)

	// Тест с невалидным форматом даты
	config := &ScenarioConfig{
		Description: "Test",
		DateFrom:    "2024/01/01", // неверный формат
		Scenarios: []Scenario{
			{Name: "test", Status: StatusDisabled},
		},
	}

	err := executor.Execute(context.Background(), config)
	if err == nil {
		t.Error("Expected error for invalid date format")
	}
}

// mockTradingSystemWithConfig - мок ТС с конфигом
type mockTradingSystemWithConfig struct {
	*mockTradingSystem
	mockConfig interface{}
}

func (m *mockTradingSystemWithConfig) GetConfig() interface{} {
	return m.mockConfig
}

func (m *mockTradingSystemWithConfig) Clone() trading_system.TradingSystem {
	return &mockTradingSystemWithConfig{mockTradingSystem: &mockTradingSystem{}, mockConfig: m.mockConfig}
}

// TestTSConfig - тестовый конфиг с time.Time
type TestTSConfig struct {
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"`
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`
	Value    float64    `yaml:"value" scenario:"name=value,type=float64"`
}

func TestApplyParams_TimeTime(t *testing.T) {
	cfg := &TestTSConfig{}
	testTime := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	params := map[string]any{
		"date_from": float64(testTime.Unix()),
		"date_to":   float64(testTime.Unix()),
		"value":     100.5,
	}

	err := ApplyParams(cfg, params)
	if err != nil {
		t.Fatalf("ApplyParams() error = %v", err)
	}

	if cfg.DateFrom == nil || cfg.DateTo == nil {
		t.Fatal("DateFrom/DateTo should not be nil")
	}
	if cfg.DateFrom.Unix() != testTime.Unix() {
		t.Errorf("DateFrom: expected %d, got %d", testTime.Unix(), cfg.DateFrom.Unix())
	}
	if cfg.DateTo.Unix() != testTime.Unix() {
		t.Errorf("DateTo: expected %d, got %d", testTime.Unix(), cfg.DateTo.Unix())
	}
	if cfg.Value != 100.5 {
		t.Errorf("Value: expected 100.5, got %f", cfg.Value)
	}
}

func TestApplyParams_TimeTimeNonPointer(t *testing.T) {
	cfg := &struct {
		DateFrom time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"`
	}{}

	testTime := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	params := map[string]any{
		"date_from": float64(testTime.Unix()),
	}

	err := ApplyParams(cfg, params)
	if err != nil {
		t.Fatalf("ApplyParams() error = %v", err)
	}

	if cfg.DateFrom.Unix() != testTime.Unix() {
		t.Errorf("DateFrom: expected %d, got %d", testTime.Unix(), cfg.DateFrom.Unix())
	}
}

func TestApplyParams_InvalidType(t *testing.T) {
	cfg := &struct {
		Field float64 `yaml:"field" scenario:"name=field,type=invalid_type"`
	}{}

	params := map[string]any{
		"field": 1.0,
	}

	err := ApplyParams(cfg, params)
	// Должна вернуть ошибку с предупреждением о неизвестном типе
	if err == nil {
		t.Error("Expected error for invalid type")
	}
	if !strings.Contains(err.Error(), "unknown type") {
		t.Errorf("Expected 'unknown type' error, got %v", err)
	}
}

func TestCloneConfig_NonPointer(t *testing.T) {
	cfg := struct{ Value int }{Value: 42}

	_, err := CloneConfig(cfg)
	if err == nil {
		t.Error("Expected error for non-pointer")
	}
	if !strings.Contains(err.Error(), "must be a pointer") {
		t.Errorf("Expected 'must be a pointer' error, got %v", err)
	}
}

func TestGetScenarioTags_Pointer(t *testing.T) {
	cfg := &TestConfig{}
	tags := GetScenarioTags(cfg)

	if len(tags) != 4 {
		t.Errorf("expected 4 tags, got %d", len(tags))
	}
}

func TestGetScenarioTags_NonStruct(t *testing.T) {
	cfg := "not a struct"
	tags := GetScenarioTags(cfg)

	if len(tags) != 0 {
		t.Errorf("expected 0 tags for non-struct, got %d", len(tags))
	}
}

// mockDividendStore - мок для DividendStore
type mockDividendStore struct {
	mockDividends []*store.Dividend
	mockErr       error
}

func (m *mockDividendStore) SaveDividends(ctx context.Context, dividends []*store.Dividend) error {
	return m.mockErr
}

func (m *mockDividendStore) GetDividendsByTicker(ctx context.Context, ticker string) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

func (m *mockDividendStore) GetUpcomingDividends(ctx context.Context) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

func (m *mockDividendStore) GetBy(ctx context.Context, filter store.DividendFilter) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

// mockPriceCandleStore - мок для PriceCandleStoreInterface
type mockPriceCandleStore struct{}

func (m *mockPriceCandleStore) AddOne(ctx context.Context, candle *store.PriceCandle) error {
	return nil
}

func (m *mockPriceCandleStore) AddBatch(ctx context.Context, candles []store.PriceCandle) error {
	return nil
}

func (m *mockPriceCandleStore) AddBatchIgnoreDuplicates(ctx context.Context, candles []store.PriceCandle) error {
	return nil
}

func (m *mockPriceCandleStore) GetPriceMaxDate(ctx context.Context) (*time.Time, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) FindBy(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) CountBy(ctx context.Context, filter store.PriceCandleFilter) (int64, error) {
	return 0, nil
}

func (m *mockPriceCandleStore) GetByID(ctx context.Context, id int64) (*store.PriceCandle, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) DeleteByFilter(ctx context.Context, filter store.PriceCandleFilter) (int64, error) {
	return 0, nil
}

func (m *mockPriceCandleStore) GetUniqueDatesFromPriceCandles(ctx context.Context, timeframe store.Timeframe) ([]time.Time, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) GetUniqueDatesFromPriceCandlesByTicker(ctx context.Context, ticker string, timeframe store.Timeframe) ([]time.Time, error) {
	return nil, nil
}

// mockDividendStoreWithTickers - мок DividendStore с дивидендами
type mockDividendStoreWithTickers struct {
	mockDividends []*store.Dividend
	mockErr       error
}

func (m *mockDividendStoreWithTickers) SaveDividends(ctx context.Context, dividends []*store.Dividend) error {
	return m.mockErr
}

func (m *mockDividendStoreWithTickers) GetDividendsByTicker(ctx context.Context, ticker string) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

func (m *mockDividendStoreWithTickers) GetUpcomingDividends(ctx context.Context) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

func (m *mockDividendStoreWithTickers) GetBy(ctx context.Context, filter store.DividendFilter) ([]*store.Dividend, error) {
	return m.mockDividends, m.mockErr
}

func TestGetDividendTickers(t *testing.T) {
	mockDividends := []*store.Dividend{
		{Ticker: "AAPL"},
		{Ticker: "GOOGL"},
		{Ticker: "AAPL"}, // duplicate
		{Ticker: "MSFT"},
	}

	mockStore := &mockDividendStoreWithTickers{
		mockDividends: mockDividends,
	}

	mockExecutor := &Executor{
		dividendStore: mockStore,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	tickers, err := mockExecutor.getDividendTickers(context.Background(), from, to)
	if err != nil {
		t.Fatalf("getDividendTickers() error = %v", err)
	}

	// Should have unique tickers: AAPL, GOOGL, MSFT
	if len(tickers) != 3 {
		t.Errorf("expected 3 tickers, got %d", len(tickers))
	}
}

func TestGetDividendTickers_Error(t *testing.T) {
	mockStore := &mockDividendStoreWithTickers{
		mockErr: fmt.Errorf("database error"),
	}

	mockExecutor := &Executor{
		dividendStore: mockStore,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	_, err := mockExecutor.getDividendTickers(context.Background(), from, to)
	if err == nil {
		t.Error("Expected error from getDividendTickers")
	}
}

func TestGetDividendTickers_NoDividends(t *testing.T) {
	mockStore := &mockDividendStoreWithTickers{
		mockDividends: []*store.Dividend{},
	}

	mockExecutor := &Executor{
		dividendStore: mockStore,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	tickers, err := mockExecutor.getDividendTickers(context.Background(), from, to)
	if err != nil {
		t.Fatalf("getDividendTickers() error = %v", err)
	}

	if len(tickers) != 0 {
		t.Errorf("expected 0 tickers, got %d", len(tickers))
	}
}

func TestGenerateBatchReport(t *testing.T) {
	mockExecutor := &Executor{}

	results := []ResultItem{
		{Code: "param1", DealList: []*deals.Deal{}},
		{Code: "param2", DealList: []*deals.Deal{}},
	}

	// Не паникует - функция требует reportGen
	mockExecutor.generateBatchReport("test_ts", results)
}

func TestGenerateIndividualReport(t *testing.T) {
	mockExecutor := &Executor{}

	deals := []*deals.Deal{
		{Ticker: "AAPL"},
	}

	// Функция пустая (TODO), просто проверим что не паникует
	mockExecutor.generateIndividualReport("test_ts", "param1", deals)
}
