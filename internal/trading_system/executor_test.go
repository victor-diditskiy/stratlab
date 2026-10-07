package trading_system

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// TestGetIdempotencyKey проверяет извлечение idempotencyKey из конфига
func TestGetIdempotencyKey(t *testing.T) {
	tests := []struct {
		name        string
		config      interface{}
		expectedKey string
		expectedErr bool
	}{
		{
			name:        "nil config",
			config:      nil,
			expectedKey: "",
		},
		{
			name:        "config without required metrics rate is rejected",
			config:      &SimpleConfig{},
			expectedKey: "",
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, _, err := getIdempotencyKey(tt.config)
			if tt.expectedErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.expectedKey != "" {
				assert.NotEmpty(t, key)
			} else {
				assert.Empty(t, key)
			}
		})
	}
}

// TestFindIdempotencyKeyField проверяет поиск поля idempotency_key через reflection
func TestFindIdempotencyKeyField(t *testing.T) {
	// Тест с nil
	key, err := FindIdempotencyKeyField(nil)
	require.NoError(t, err)
	assert.Empty(t, key)
}

// TestExecutionResult_Structure проверяет структуру ExecutionResult
func TestExecutionResult_Structure(t *testing.T) {
	result := &ExecutionResult{
		Execution: &store.TradingSystemExecution{
			ID:             "test-id",
			TSName:         "Momentum",
			IdempotencyKey: "keep_period=3",
		},
		IsSkipped: false,
	}

	assert.NotNil(t, result.Execution)
	assert.Equal(t, "Momentum", result.Execution.TSName)
	assert.False(t, result.IsSkipped)
}

// TestReportGeneratorExists проверяет что reportGenerator можно создать
func TestReportGeneratorExists(t *testing.T) {
	gen := report.NewReportGenerator(nil)
	assert.NotNil(t, gen)
}

// TestTradingSystemExecutor_Creation проверяет создание executor без моков
func TestTradingSystemExecutor_Creation(t *testing.T) {
	// Нельзя создать executor без реализации TradingSystem
	// Тестируем только структуру
	execStore := store.NewExecutionStore(nil)
	dealStore := store.NewDealStore(nil)
	reportStore := store.NewReportStore(nil)

	// Проверяем что stores создаются
	assert.NotNil(t, execStore)
	assert.NotNil(t, dealStore)
	assert.NotNil(t, reportStore)
}

// TestGetConfig_NilConfig проверяет работу с nil конфигом
func TestGetConfig_NilConfig(t *testing.T) {
	key, _, err := getIdempotencyKey(nil)
	require.NoError(t, err)
	assert.Empty(t, key)
}

// TestGetConfig_PointerConfig проверяет работу с указателем на конфиг
func TestGetConfig_PointerConfig(t *testing.T) {
	config := &SimpleConfig{}
	key, _, err := getIdempotencyKey(config)
	require.NoError(t, err)
	// SimpleConfig не имеет GenerateKey, поэтому пустой ключ
	assert.Empty(t, key)
}

// BenchmarkGetIdempotencyKey - бенчмарк для getIdempotencyKey
func BenchmarkGetIdempotencyKey(b *testing.B) {
	config := &DivFarmingConfig{
		IdempotencyKey: []string{"keep_period", "commission_rate"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = getIdempotencyKey(config)
	}
}

// TestExecutor_StoresNotNil проверяет что store можно создать
func TestExecutor_StoresNotNil(t *testing.T) {
	// Создаём stores с nil DB (для тестов логики)
	execStore := store.NewExecutionStore(nil)
	dealStore := store.NewDealStore(nil)
	reportStore := store.NewReportStore(nil)

	// Проверяем что объекты создались (будут nil внутри, но объект не nil)
	assert.NotNil(t, execStore)
	assert.NotNil(t, dealStore)
	assert.NotNil(t, reportStore)
}
