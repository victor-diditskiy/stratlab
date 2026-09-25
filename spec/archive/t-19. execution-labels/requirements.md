# Требования: Метки прогонов (t-19)

## Резюме задачи

Реализовать функционал меток (labels) для прогонов trading system, позволяющий маркировать каждый прогон параметрами конфига. Метки сохраняются в БД и используются для поиска и фильтрации прогонов.

## Уточнения

### Формат idempotencyKey
**Q**: Какой точный формат idempotencyKey?
**A**: Ключ=Значение;Ключ=Значение;... Пример: `date_from=2025-01-01;commission_rate=0.00049;keep_period=3`

### Вложенные параметры
**Q**: Как извлекать вложенные параметры (key.subkey)?
**A**: Парсить из key.subkey (пример: `start_window_time.hour=10`)

### Булевы значения
**A**: Хранить как "true"/"false" (строки)

### Числовые значения
**A**: Хранить как строки (TEXT), не преобразовывать в числа

### Специальные символы
**A**: Экранировать `;` и `=` внутри значений не требуется — в параметрах конфига они не используются

### Обработка пустых значений
**Q**: Как обрабатывать пустые значения (key=)?
**A**: Пропускать параметры с пустым значением — не создавать метку

### Место вызова
**Q**: Где вызывать алгоритм связывания меток?
**A**: В ExecutionStore при создании прогона, после вставки записи в trading_system_executions. ExecutionLabelStore — отдельная структура (не вложенная в Store)

## Схема данных (3 отдельные миграции)

### Миграция 1: Таблица execution_labels (справочник меток)
```sql
CREATE TABLE IF NOT EXISTS public.execution_labels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,  -- keep_period, commission_rate, etc.
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Индекс для быстрого поиска по имени
CREATE INDEX idx_execution_labels_name ON public.execution_labels (name);
```

### Миграция 2: Таблица execution_label_values (справочник значений меток)
```sql
CREATE TABLE IF NOT EXISTS public.execution_label_values (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label_id UUID NOT NULL REFERENCES execution_labels(id),
    value TEXT NOT NULL,  -- "1", "0.00049", "alfa", "true"
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(label_id, value)  -- уникальность значения в рамках метки
);

CREATE INDEX idx_label_values_label_id ON public.execution_label_values (label_id);
```

### Миграция 3: Таблица execution_label_bindings (связи прогонов со значениями меток)
```sql
CREATE TABLE IF NOT EXISTS public.execution_label_bindings (
    execution_id UUID NOT NULL REFERENCES trading_system_executions(id) ON DELETE CASCADE,
    label_value_id UUID NOT NULL REFERENCES execution_label_values(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(execution_id, label_value_id)
);

CREATE INDEX idx_bindings_execution_id ON public.execution_label_bindings (execution_id);
CREATE INDEX idx_bindings_label_value_id ON public.execution_label_bindings (label_value_id);
```

## Сущности Go

```go
// ExecutionLabel — метка (параметр конфига)
type ExecutionLabel struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`      // keep_period, commission_rate, etc.
    CreatedAt time.Time `json:"created_at"`
}

// ExecutionLabelValue — значение метки
type ExecutionLabelValue struct {
    ID        string    `json:"id"`
    LabelID   string    `json:"label_id"`
    Value     string    `json:"value"`     // "1", "0.00049", "alfa"
    CreatedAt time.Time `json:"created_at"`
}

// ExecutionLabelBinding — связь прогона со значением метки (публичный интерфейс)
type ExecutionLabelBinding struct {
    Execution   *TradingSystemExecution
    LabelValue  *ExecutionLabelValue
    CreatedAt   time.Time
}

// ExecutionLabelBindingRaw — внутренняя структура для работы с БД
type ExecutionLabelBindingRaw struct {
    ExecutionID  string    `json:"execution_id"`
    LabelValueID string    `json:"label_value_id"`
    CreatedAt    time.Time `json:"created_at"`
}
```

## Интерфейс хранилища (ExecutionLabelStoreInterface)

```go
type ExecutionLabelStoreInterface interface {
    // Метки
    GetOrCreateLabel(ctx context.Context, name string) (*ExecutionLabel, error)
    GetLabelByName(ctx context.Context, name string) (*ExecutionLabel, error)

    // Пакетное создание меток
    GetOrCreateLabelsBatch(ctx context.Context, names []string) (map[string]*ExecutionLabel, error)
    // Возвращает map: labelName -> *ExecutionLabel

    // Значения меток
    GetOrCreateLabelValue(ctx context.Context, labelID string, value string) (*ExecutionLabelValue, error)
    GetLabelValuesByLabelID(ctx context.Context, labelID string) ([]ExecutionLabelValue, error)

    // Пакетное создание значений меток
    GetOrCreateLabelValuesBatch(ctx context.Context, labelValues map[string]string) (map[string]*ExecutionLabelValue, error)
    // labelValues: map[labelID]value — ключ = ID метки, а не имя!

    // Связи
    BindLabelValue(ctx context.Context, executionID string, labelValueID string) error

    // Пакетное создание связей
    BindLabelValuesBatch(ctx context.Context, executionID string, labelValueIDs []string) error

    // Запросы
    GetExecutionsByLabel(ctx context.Context, labelName string) ([]string, error) // UC-1
    GetExecutionsByLabelValue(ctx context.Context, labelValueID string) ([]string, error)
    GetExecutionsByLabelWithValue(ctx context.Context, labelName string, value string) ([]string, error)
    GetExecutionsByLabels(ctx context.Context, labels map[string]string) ([]string, error) // UC-3
}
```

## Структура ExecutionLabelStore (отдельная структура)

```go
// ExecutionLabelStore — отдельная структура, не вложенная в Store
type ExecutionLabelStore struct {
    db *sql.DB
}

func NewExecutionLabelStore(db *sql.DB) *ExecutionLabelStore {
    return &ExecutionLabelStore{db: db}
}
```

## Алгоритм создания прогона с метками

```
1. Парсить idempotency_key (формат: key1=value1;key2=value2;...)
   - Пропускать пустые значения (key=)
2. Собрать список имён меток: [keep_period, commission_rate, start_window_time.hour, ...]
3. Пакетно получить/создать метки (GetOrCreateLabelsBatch) → map[labelName]*ExecutionLabel
4. Собрать map[labelID]value:
   - Для каждого labelName из шага 2 взять labelID из результата шага 3
   - Взять значение из распарсенного idempotency_key
5. Пакетно получить/создать значения меток (GetOrCreateLabelValuesBatch) → map[labelID]*ExecutionLabelValue
6. Собрать список labelValueIDs из результата шага 5
7. Пакетно создать связи (BindLabelValuesBatch)
```

## Структура файлов

### Новые файлы: internal/store/

- `execution_label.go` — сущности (ExecutionLabel, ExecutionLabelValue, ExecutionLabelBinding)
- `execution_label_store.go` — методы ExecutionLabelStore
- `execution_label_parser.go` — парсинг idempotencyKey
- `execution_label_store_test.go` — интеграционные тесты

### Миграции

- `migrations/20260608000001_create_execution_labels.sql`
- `migrations/20260608000002_create_execution_label_values.sql`
- `migrations/20260608000003_create_execution_label_bindings.sql`

### Изменения

- `internal/store/execution.go` — добавить вызов связывания меток при создании прогона

## Финальные требования

1. Создать три таблицы в БД: `execution_labels`, `execution_label_values`, `execution_label_bindings`
2. Реализовать сущности Go: `ExecutionLabel`, `ExecutionLabelValue`, `ExecutionLabelBinding`
3. Реализовать интерфейс хранилища `ExecutionLabelStoreInterface`
4. Реализовать ExecutionLabelStore как отдельную структуру (не вложенную в Store)
5. Реализовать парсинг idempotencyKey с поддержкой вложенных параметров (key.subkey), с пропуском пустых значений
6. Автоматическое связывание меток при создании прогона (в ExecutionStore)
7. Поиск прогонов по метке (любое значение) — UC-1
8. Поиск прогонов по значению метки — UC-2
9. Поиск прогонов по комбинации меток — UC-3
10. Обеспечить уникальность меток и их значений — UC-5
11. Использовать пакетные операции (batch) для производительности
12. Написать интеграционные тесты

## Область изменений

- Домены этого сервиса: store, trading_system
- Зависимости от других сервисов: нет
- Новые файлы: `internal/store/execution_label.go`, `internal/store/execution_label_store.go`, `internal/store/execution_label_parser.go`, `internal/store/execution_label_store_test.go`
- Изменения: `internal/store/execution.go`