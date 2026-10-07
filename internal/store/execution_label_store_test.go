package store

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func setupExecutionLabelTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")
	prefix := testFixturePrefix(t)

	cleanup := func() {
		statements := []struct {
			query string
			args  []any
		}{
			{"DELETE FROM trading_system_executions WHERE idempotency_key LIKE $1", []any{prefix + "%"}},
			{"DELETE FROM execution_label_values WHERE label_id IN (SELECT id FROM execution_labels WHERE left(name, length($1))=$1 AND substring(name, length($1)+1, 1)='_')", []any{prefix}},
			{"DELETE FROM execution_labels WHERE left(name, length($1))=$1 AND substring(name, length($1)+1, 1)='_'", []any{prefix}},
		}
		for _, statement := range statements {
			if _, err := db.Exec(statement.query, statement.args...); err != nil {
				t.Errorf("cleanup execution-label fixtures: %v", err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}

	return db, cleanup
}

func executionTestLabel(t testing.TB, name string) string {
	t.Helper()
	return testFixturePrefix(t) + "_" + name
}

// Тесты базовых методов работы с метками

func TestExecutionLabelStore_GetOrCreateLabel(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем новую метку
	label, err := store.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err, "Failed to create label")
	assert.NotEmpty(t, label.ID)
	assert.Equal(t, executionTestLabel(t, "keep_period"), label.Name)

	// Получаем существующую метку
	label2, err := store.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)
	assert.Equal(t, label.ID, label2.ID, "ID должен совпадать при повторном запросе")
}

func TestExecutionLabelStore_GetLabelByName(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем метку
	created, err := store.GetOrCreateLabel(ctx, executionTestLabel(t, "commission_rate"))
	require.NoError(t, err)

	// Получаем по имени
	found, err := store.GetLabelByName(ctx, executionTestLabel(t, "commission_rate"))
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, created.ID, found.ID)

	// Несуществующая метка
	notFound, err := store.GetLabelByName(ctx, executionTestLabel(t, "non_existent"))
	require.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestExecutionLabelStore_GetOrCreateLabelsBatch(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	names := []string{executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate"), executionTestLabel(t, "start_window_time.hour")}

	// Пакетное создание
	labels, err := store.GetOrCreateLabelsBatch(ctx, names)
	require.NoError(t, err)
	assert.Len(t, labels, 3)
	assert.NotEmpty(t, labels[0].ID)
	assert.Equal(t, executionTestLabel(t, "keep_period"), labels[0].Name)
	assert.NotEmpty(t, labels[1].ID)
	assert.Equal(t, executionTestLabel(t, "commission_rate"), labels[1].Name)
	assert.NotEmpty(t, labels[2].ID)
	assert.Equal(t, executionTestLabel(t, "start_window_time.hour"), labels[2].Name)

	// Повторный вызов должен вернуть те же IDs
	labels2, err := store.GetOrCreateLabelsBatch(ctx, names)
	require.NoError(t, err)
	assert.Equal(t, labels[0].ID, labels2[0].ID)

	// Пустой список
	empty, err := store.GetOrCreateLabelsBatch(ctx, []string{})
	require.NoError(t, err)
	assert.Empty(t, empty)

	// Тест с дубликатами во входных данных
	// Порядок должен сохраняться, дубликаты должны получить тот же ID
	duplicates := []string{executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate"), executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate"), executionTestLabel(t, "start_window_time.hour"), executionTestLabel(t, "keep_period")}
	labelsDup, err := store.GetOrCreateLabelsBatch(ctx, duplicates)
	require.NoError(t, err)
	assert.Len(t, labelsDup, 6)
	// Все executionTestLabel(t, "keep_period") должны указывать на одну метку
	assert.Equal(t, labelsDup[0].ID, labelsDup[2].ID)
	assert.Equal(t, labelsDup[0].ID, labelsDup[5].ID)
	// Все executionTestLabel(t, "commission_rate") должны указывать на одну метку
	assert.Equal(t, labelsDup[1].ID, labelsDup[3].ID)
	// start_window_time.hour - отдельная метка (не дубликат)
	assert.NotEqual(t, labelsDup[0].ID, labelsDup[4].ID)
	// Порядок должен соответствовать порядку входных данных
	assert.Equal(t, executionTestLabel(t, "keep_period"), labelsDup[0].Name)
	assert.Equal(t, executionTestLabel(t, "commission_rate"), labelsDup[1].Name)
	assert.Equal(t, executionTestLabel(t, "keep_period"), labelsDup[2].Name)
	assert.Equal(t, executionTestLabel(t, "start_window_time.hour"), labelsDup[4].Name)
}

// Тесты работы со значениями меток

func TestExecutionLabelStore_GetOrCreateLabelValue(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем метку
	label, err := store.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)

	// Создаем значение
	value, err := store.GetOrCreateLabelValue(ctx, label.ID, "3")
	require.NoError(t, err)
	assert.NotEmpty(t, value.ID)
	assert.Equal(t, label.ID, value.LabelID)
	assert.Equal(t, "3", value.Value)

	// Получаем существующее
	value2, err := store.GetOrCreateLabelValue(ctx, label.ID, "3")
	require.NoError(t, err)
	assert.Equal(t, value.ID, value2.ID)

	// Другое значение для той же метки
	value3, err := store.GetOrCreateLabelValue(ctx, label.ID, "5")
	require.NoError(t, err)
	assert.NotEqual(t, value.ID, value3.ID)
}

func TestExecutionLabelStore_GetLabelValuesByLabelID(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем метку и значения
	label, _ := store.GetOrCreateLabel(ctx, executionTestLabel(t, "commission_rate"))
	store.GetOrCreateLabelValue(ctx, label.ID, "0.00049")
	store.GetOrCreateLabelValue(ctx, label.ID, "0.001")

	// Получаем все значения
	values, err := store.GetLabelValuesByLabelID(ctx, label.ID)
	require.NoError(t, err)
	assert.Len(t, values, 2)
}

func TestExecutionLabelStore_GetOrCreateLabelValuesBatch(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	store := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем метки
	labels, err := store.GetOrCreateLabelsBatch(ctx, []string{executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate")})
	require.NoError(t, err)

	// Создаем значения (slice в том же порядке)
	inputs := []LabelValueInput{
		{LabelID: labels[0].ID, Value: "3"},
		{LabelID: labels[1].ID, Value: "0.00049"},
	}

	values, err := store.GetOrCreateLabelValuesBatch(ctx, inputs)
	require.NoError(t, err)
	assert.Len(t, values, 2)
	assert.Equal(t, "3", values[0].Value)
	assert.Equal(t, "0.00049", values[1].Value)

	// Пустой список
	empty, err := store.GetOrCreateLabelValuesBatch(ctx, []LabelValueInput{})
	require.NoError(t, err)
	assert.Empty(t, empty)

	// Тест с дубликатами во входных данных
	// Порядок должен сохраняться, дубликаты должны получить тот же ID
	inputsDup := []LabelValueInput{
		{LabelID: labels[0].ID, Value: "3"},
		{LabelID: labels[1].ID, Value: "0.00049"},
		{LabelID: labels[0].ID, Value: "3"},
		{LabelID: labels[1].ID, Value: "0.00049"},
		{LabelID: labels[0].ID, Value: "5"},
		{LabelID: labels[0].ID, Value: "3"},
	}
	valuesDup, err := store.GetOrCreateLabelValuesBatch(ctx, inputsDup)
	require.NoError(t, err)
	assert.Len(t, valuesDup, 6)
	// Все "3" для keep_period должны указывать на одно значение
	assert.Equal(t, valuesDup[0].ID, valuesDup[2].ID)
	assert.Equal(t, valuesDup[0].ID, valuesDup[5].ID)
	// Все "0.00049" для commission_rate должны указывать на одно значение
	assert.Equal(t, valuesDup[1].ID, valuesDup[3].ID)
	// Порядок должен соответствовать порядку входных данных
	assert.Equal(t, "3", valuesDup[0].Value)
	assert.Equal(t, "0.00049", valuesDup[1].Value)
	assert.Equal(t, "3", valuesDup[2].Value)
}

// Тесты связывания меток с прогонами

func TestExecutionLabelStore_BindLabelValue(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	labelStore := NewExecutionLabelStore(db)
	execStore := NewExecutionStore(db)
	ctx := context.Background()

	// Создаем прогон
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_label_bind_001",
	}
	createdExec, err := execStore.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Создаем метку и значение
	label, _ := labelStore.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	labelValue, _ := labelStore.GetOrCreateLabelValue(ctx, label.ID, "3")

	// Связываем
	err = labelStore.BindLabelValue(ctx, createdExec.ID, labelValue.ID)
	require.NoError(t, err)

	// Проверяем, что связь создана
	executions, err := labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)
	assert.Contains(t, executions, createdExec.ID)
}

func TestExecutionLabelStore_BindLabelValuesBatch(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	labelStore := NewExecutionLabelStore(db)
	execStore := NewExecutionStore(db)
	ctx := context.Background()

	// Создаем прогон
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_label_bind_batch_001",
	}
	createdExec, err := execStore.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Создаем метки и значения
	labels, _ := labelStore.GetOrCreateLabelsBatch(ctx, []string{executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate")})
	inputs := []LabelValueInput{
		{LabelID: labels[0].ID, Value: "3"},
		{LabelID: labels[1].ID, Value: "0.00049"},
	}
	labelValues, _ := labelStore.GetOrCreateLabelValuesBatch(ctx, inputs)

	// Пакетное связывание
	labelValueIDs := []string{
		labelValues[0].ID,
		labelValues[1].ID,
	}
	err = labelStore.BindLabelValuesBatch(ctx, createdExec.ID, labelValueIDs)
	require.NoError(t, err)

	// Проверяем
	executions, err := labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)
	assert.Contains(t, executions, createdExec.ID)

	executions2, err := labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "commission_rate"))
	require.NoError(t, err)
	assert.Contains(t, executions2, createdExec.ID)
}

// Тесты поиска прогонов по меткам

func TestExecutionLabelStore_GetExecutionsByLabel(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	labelStore := NewExecutionLabelStore(db)
	execStore := NewExecutionStore(db)
	ctx := context.Background()

	// Создаем прогон с меткой
	label, _ := labelStore.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	labelValue, _ := labelStore.GetOrCreateLabelValue(ctx, label.ID, "3")

	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_search_by_label_001",
	}
	createdExec, _ := execStore.CreateExecution(ctx, exec)
	_ = labelStore.BindLabelValue(ctx, createdExec.ID, labelValue.ID)

	// Поиск по метке (любое значение)
	executions, err := labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)
	assert.Contains(t, executions, createdExec.ID)

	// Метка без прогонов
	empty, err := labelStore.GetExecutionsByLabel(ctx, "non_existent_label")
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestExecutionLabelStore_GetExecutionsByLabelWithValue(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	labelStore := NewExecutionLabelStore(db)
	execStore := NewExecutionStore(db)
	ctx := context.Background()

	// Создаем метку с разными значениями
	label, _ := labelStore.GetOrCreateLabel(ctx, executionTestLabel(t, "keep_period"))
	labelValue1, _ := labelStore.GetOrCreateLabelValue(ctx, label.ID, "3")
	labelValue2, _ := labelStore.GetOrCreateLabelValue(ctx, label.ID, "5")

	exec1 := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_search_value_001",
	}
	exec2 := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_search_value_002",
	}

	createdExec1, _ := execStore.CreateExecution(ctx, exec1)
	createdExec2, _ := execStore.CreateExecution(ctx, exec2)

	_ = labelStore.BindLabelValue(ctx, createdExec1.ID, labelValue1.ID)
	_ = labelStore.BindLabelValue(ctx, createdExec2.ID, labelValue2.ID)

	// Поиск по метке со значением "3"
	executions, err := labelStore.GetExecutionsByLabelWithValue(ctx, executionTestLabel(t, "keep_period"), "3")
	require.NoError(t, err)
	assert.Contains(t, executions, createdExec1.ID)
	assert.NotContains(t, executions, createdExec2.ID)

	// Несуществующее значение
	empty, err := labelStore.GetExecutionsByLabelWithValue(ctx, executionTestLabel(t, "keep_period"), "999")
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestExecutionLabelStore_GetExecutionsByLabels(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	labelStore := NewExecutionLabelStore(db)
	execStore := NewExecutionStore(db)
	ctx := context.Background()

	// Создаем метки
	labels, _ := labelStore.GetOrCreateLabelsBatch(ctx, []string{executionTestLabel(t, "keep_period"), executionTestLabel(t, "commission_rate")})
	inputs := []LabelValueInput{
		{LabelID: labels[0].ID, Value: "3"},
		{LabelID: labels[1].ID, Value: "0.00049"},
	}
	labelValues, _ := labelStore.GetOrCreateLabelValuesBatch(ctx, inputs)

	// Прогон с нужными метками
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_search_multi_001",
	}
	createdExec, _ := execStore.CreateExecution(ctx, exec)

	for _, lv := range labelValues {
		_ = labelStore.BindLabelValue(ctx, createdExec.ID, lv.ID)
	}

	// Поиск по комбинации меток
	labelsMap := map[string]string{
		executionTestLabel(t, "keep_period"):     "3",
		executionTestLabel(t, "commission_rate"): "0.00049",
	}
	executions, err := labelStore.GetExecutionsByLabels(ctx, labelsMap)
	require.NoError(t, err)
	assert.Contains(t, executions, createdExec.ID)

	// Несуществующая комбинация
	wrongLabels := map[string]string{
		executionTestLabel(t, "keep_period"):     "3",
		executionTestLabel(t, "commission_rate"): "0.999", // неверное значение
	}
	empty, err := labelStore.GetExecutionsByLabels(ctx, wrongLabels)
	require.NoError(t, err)
	assert.Empty(t, empty)

	// Пустой запрос
	empty2, err := labelStore.GetExecutionsByLabels(ctx, map[string]string{})
	require.NoError(t, err)
	assert.Nil(t, empty2)
}

// Тесты парсера idempotencyKey

func TestParseIdempotencyKey(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		expected map[string]string
	}{
		{
			name:     "пустая строка",
			key:      "",
			expected: map[string]string{},
		},
		{
			name:     "один параметр",
			key:      "keep_period=3",
			expected: map[string]string{"keep_period": "3"},
		},
		{
			name:     "несколько параметров",
			key:      "keep_period=3;commission_rate=0.00049",
			expected: map[string]string{"keep_period": "3", "commission_rate": "0.00049"},
		},
		{
			name:     "вложенные параметры",
			key:      "start_window_time.hour=10;start_window_time.minute=30",
			expected: map[string]string{"start_window_time.hour": "10", "start_window_time.minute": "30"},
		},
		{
			name:     "пропуск пустых значений",
			key:      "keep_period=3;empty=;commission_rate=0.00049",
			expected: map[string]string{"keep_period": "3", "commission_rate": "0.00049"},
		},
		{
			name:     "пропуск пустых имен",
			key:      "=value;=another",
			expected: map[string]string{},
		},
		{
			name:     "пробелы вокруг",
			key:      " keep_period = 3 ; commission_rate = 0.00049 ",
			expected: map[string]string{"keep_period": "3", "commission_rate": "0.00049"},
		},
		{
			name:     "пропуск параметров без equals",
			key:      "keep_period=3;invalid;commission_rate=0.00049",
			expected: map[string]string{"keep_period": "3", "commission_rate": "0.00049"},
		},
		{
			name:     "булевы значения",
			key:      "enabled=true;disabled=false",
			expected: map[string]string{"enabled": "true", "disabled": "false"},
		},
		{
			name:     "числовые значения",
			key:      "period=30;rate=0.05",
			expected: map[string]string{"period": "30", "rate": "0.05"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseIdempotencyKey(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Финальные интеграционные тесты: создание прогона с метками

func TestExecutionStore_CreateExecutionWithLabels(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	execStore := NewExecutionStore(db)
	labelStore := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем прогон с метками в idempotencyKey
	exec := &TradingSystemExecution{
		TSName: "Momentum",
		IdempotencyKey: fmt.Sprintf("%s=1;%s=3;%s=0.00049;%s=10",
			executionTestLabel(t, "scope"), executionTestLabel(t, "keep_period"),
			executionTestLabel(t, "commission_rate"), executionTestLabel(t, "start_window_time.hour")),
		FromDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	created, err := execStore.CreateExecution(ctx, exec)
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)

	// Проверяем, что метки созданы
	executions, err := labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "keep_period"))
	require.NoError(t, err)
	assert.Contains(t, executions, created.ID)

	executions, err = labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "commission_rate"))
	require.NoError(t, err)
	assert.Contains(t, executions, created.ID)

	executions, err = labelStore.GetExecutionsByLabel(ctx, executionTestLabel(t, "start_window_time.hour"))
	require.NoError(t, err)
	assert.Contains(t, executions, created.ID)

	// Проверяем поиск по значению
	executions, err = labelStore.GetExecutionsByLabelWithValue(ctx, executionTestLabel(t, "keep_period"), "3")
	require.NoError(t, err)
	assert.Contains(t, executions, created.ID)

	// Проверяем поиск по комбинации
	labelsMap := map[string]string{
		executionTestLabel(t, "keep_period"):            "3",
		executionTestLabel(t, "commission_rate"):        "0.00049",
		executionTestLabel(t, "start_window_time.hour"): "10",
	}
	executions, err = labelStore.GetExecutionsByLabels(ctx, labelsMap)
	require.NoError(t, err)
	assert.Contains(t, executions, created.ID)
}

func TestExecutionStore_CreateExecutionWithoutLabels(t *testing.T) {
	db, cleanup := setupExecutionLabelTestDB(t)
	defer cleanup()

	execStore := NewExecutionStore(db)
	labelStore := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Создаем прогон без меток
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_without_labels",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	created, err := execStore.CreateExecution(ctx, exec)
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)

	// Меток быть не должно
	executions, err := labelStore.GetExecutionsByLabel(ctx, "any_label")
	require.NoError(t, err)
	assert.NotContains(t, executions, created.ID)
}
