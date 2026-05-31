package scenario

import (
	"context"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestExecutor_Execute_NoEnabledScenarios(t *testing.T) {
	// Очищаем фабрики перед тестом
	tsFactories = make(map[string]tsFactoryFunc)

	executor := NewExecutor(nil, nil, nil, nil)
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

	executor := NewExecutor(nil, nil, nil, nil)
	config := &ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				Status:        StatusEnabled,
				TradingSystem: "unknown_ts",
				BaseConfig:    "config.yaml",
				Parameters:    []Parameter{},
			},
		},
	}

	// Не регистрируем фабрику - ожидаем ошибку
	err := executor.Execute(context.Background(), config)
	if err != nil {
		t.Errorf("Expected no error (warning logged), got %v", err)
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
		t.Fatal("Expected factory to be registered")
	}

	ts, err := factory("test_config.yaml")
	if err != nil {
		t.Fatalf("Factory error: %v", err)
	}
	if ts != mockTS {
		t.Error("Expected mock TS to be returned")
	}
}

func TestCreateTradingSystem_NotRegistered(t *testing.T) {
	// Очищаем фабрики перед тестом
	tsFactories = make(map[string]tsFactoryFunc)

	_, err := CreateTradingSystem("nonexistent", "config.yaml")
	if err == nil {
		t.Error("Expected error for unregistered TS")
	}
	if err.Error() != "unknown trading system: nonexistent (not registered)" {
		t.Errorf("Unexpected error: %v", err)
	}
}

// mockTradingSystem - мок для TradingSystem
type mockTradingSystem struct {
	mockDeals []*deals.Deal
	mockErr   error
}

func (m *mockTradingSystem) Execute(ctx context.Context, tickers []string, from, to time.Time) ([]*deals.Deal, error) {
	return m.mockDeals, m.mockErr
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