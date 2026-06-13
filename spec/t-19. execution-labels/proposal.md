# Метки прогонов

## Цель  

Дать возможность маркировать прогоны по отдельным параметрам конфига, чтобы:
- искать прогоны имеющим конкретную метку.
- искать прогоны имеющие метку с определенным значением

## Метка

Меткой является отдельный параметр конфига. Метка может содержать разные значения.

Пример меток для конкретного idempotencyKey:

### idempotencyKey
```
date_from=2025-01-01 00:00:00 +0000 UTC;date_to=2025-01-11 00:00:00 +0000 UTC;commission_rate=0.00049;allocation_per_position=1;filter_by_broker=alfa;keep_period=3;entry_candle=30;exit_candle=30;enable_slippage=true
```

### Метки
```
    date_from=2025-01-01 00:00:00 +0000 UTC
    date_to=2025-01-11 00:00:00 +0000 UTC
    commission_rate=0.00049
    allocation_per_position=1
    filter_by_broker=alfa
    keep_period=3
    entry_candle=30
    exit_candle=30
    enable_slippage=true
```

### Структура меток

Одна и та же метка может содержать разные значения для разных прогонов. Поэтому нужно раздельно хранить все доступные метки и их значения

Необходимо обеспечить уникальность меток и их значений. 

#### Пример меток с разными значениями

```
keep_period=1
keep_period=2
keep_period=3
```

### Структура связей между прогонами, метками и значениями меток 

#### Метки к значениям

1-to-*, где у 1 метки может быть несколько значений, а у одного значения может быть только 1 метка

#### Прогоны к значениям меток

*-to-*, где у 1 прогона может быть множество значений, а у одного значения может быть множество прогонов

---

## Корнейкейсы

### UC-1: Поиск прогонов по метке (любое значение)

> **Как** пользователь, **я хочу** найти все прогоны с определённой меткой (независимо от значения), **чтобы** анализировать все эксперименты с конкретным параметром.

**Пример:** найти все прогоны с меткой `keep_period` (значения 1, 2, 3, ...)

### UC-2: Поиск прогонов по значению метки

> **Как** пользователь, **я хочу** найти прогоны с меткой имеющей конкретное значение, **чтобы** сравнить результаты при фиксированном параметре.

**Пример:** найти все прогоны где `commission_rate=0.00049`

### UC-3: Поиск прогонов по комбинации меток

> **Как** пользователь, **я хочу** найти прогоны имеющие одновременно несколько меток с определёнными значениями, **чтобы** получить узкую выборку экспериментов.

**Пример:** найти прогоны с `commission_rate=0.00049` И `allocation_per_position=1`

### UC-4: Создание прогона с автоматическим связыванием меток

> **Как** система, **я хочу** автоматически извлекать параметры конфига и связывать их с прогоном, **чтобы** обеспечить полноту данных о прогоне.

**Пример:** при создании прогона автоматически парсить `idempotency_key` и создавать записи в таблицах меток

### UC-5: Уникальность меток и значений

> **Как** система, **я хочу** обеспечить уникальность меток и их значений, **чтобы** избежать дублирования при повторных прогонах.

**Пример:** при втором прогоне с тем же `keep_period=3` использовать существующую запись значения метки

### UC-6: Вложенные параметры конфига

> **Как** система, **я хочу** формировать метку для вложенных параметров по шаблону `key1.subkey1`, **чтобы** корректно обрабатывать составные конфиги.

**Пример из ts_config.go:**
```yaml
start_window_time:
  hour: 10
  minute: 30
```
→ метка: `start_window_time.hour=10`
→ метка: `start_window_time.minute=30`

---

## Схема данных

```sql
-- Таблица меток (справочник)
CREATE TABLE IF NOT EXISTS public.execution_labels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,  -- keep_period, commission_rate, etc.
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Таблица значений меток (справочник)
CREATE TABLE IF NOT EXISTS public.execution_label_values (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label_id UUID NOT NULL REFERENCES execution_labels(id),
    value TEXT NOT NULL,  -- "1", "0.00049", "alfa", "true"
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(label_id, value)  -- уникальность значения в рамках метки
);

-- Таблица связей прогонов со значениями меток
CREATE TABLE IF NOT EXISTS public.execution_label_bindings (
    execution_id UUID NOT NULL REFERENCES trading_system_executions(id) ON DELETE CASCADE,
    label_value_id UUID NOT NULL REFERENCES execution_label_values(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(execution_id, label_value_id)
);

-- Индексы
CREATE INDEX idx_label_values_label_id ON public.execution_label_values (label_id);
CREATE INDEX idx_bindings_execution_id ON public.execution_label_bindings (execution_id);
CREATE INDEX idx_bindings_label_value_id ON public.execution_label_bindings (label_value_id);
```

---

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

// ExecutionLabelBinding — связь прогона со значением метки
type ExecutionLabelBinding struct {
    ExecutionID   string    `json:"execution_id"`
    LabelValueID  string    `json:"label_value_id"`
    CreatedAt     time.Time `json:"created_at"`
}
```

---

## Интерфейс хранилища (ExecutionLabelStoreInterface)

```go
type ExecutionLabelStoreInterface interface {
    // Метки
    GetOrCreateLabel(ctx context.Context, name string) (*ExecutionLabel, error)
    GetLabelByName(ctx context.Context, name string) (*ExecutionLabel, error)

    // Пакетное создание меток
    GetOrCreateLabelsBatch(ctx context.Context, names []string) (map[string]*ExecutionLabel, error)

    // Значения меток
    GetOrCreateLabelValue(ctx context.Context, labelID string, value string) (*ExecutionLabelValue, error)
    GetLabelValuesByLabelID(ctx context.Context, labelID string) ([]ExecutionLabelValue, error)

    // Пакетное создание значений меток
    GetOrCreateLabelValuesBatch(ctx context.Context, labelValues map[string]string) (map[string]*ExecutionLabelValue, error)
    // map: label_name -> *ExecutionLabelValue (label_name используется как ключ для связи с меткой)

    // Связи
    BindLabelValue(ctx context.Context, executionID string, labelValueID string) error

    // Пакетное создание связей
    BindLabelValuesBatch(ctx context.Context, executionID string, labelValueIDs []string) error

    // Запросы
    GetExecutionsByLabel(ctx context.Context, labelName string) ([]string, error) // UC-1: поиск по метке (любое значение)
    GetExecutionsByLabelValue(ctx context.Context, labelValueID string) ([]string, error)
    GetExecutionsByLabelWithValue(ctx context.Context, labelName string, value string) ([]string, error)
    GetExecutionsByLabels(ctx context.Context, labels map[string]string) ([]string, error) // UC-3
}
```

---

## Алгоритм создания прогона с метками

```
1. Парсить idempotency_key (формат: key1=value1;key2=value2;...)
   - Поддержка вложенных параметров: key1.subkey1=value
2. Собрать список имён меток: [keep_period, commission_rate, start_window_time.hour, ...]
3. Пакетно получить/создать метки (GetOrCreateLabelsBatch) → map[labelName]*ExecutionLabel
4. Собрать map[labelName]value: {keep_period: "3", commission_rate: "0.00049", ...}
5. Пакетно получить/создать значения меток (GetOrCreateLabelValuesBatch) → map[labelName]*ExecutionLabelValue
6. Собрать список labelValueIDs из результата
7. Пакетно создать связи (BindLabelValuesBatch)
```

---

## Файлы для модификации

1. **spec/t-19. execution-labels/proposal.md** — дополнено корнейкейсами, схемой, сущностями

> **Примечание:** Для реализации функционала меток потребуется создание пакета `internal/trading_system/execution_label/`

---

## Критерии приёмки

- [ ] Proposal содержит описание UC-1..UC-6
- [ ] Схема данных определена для всех трёх таблиц
  - execution_label_values.value — TEXT
  - execution_label_values: UNIQUE(label_id, value)
  - execution_label_bindings: UNIQUE(execution_id, label_value_id)
- [ ] Go-сущности соответствуют схеме
- [ ] Интерфейс хранилища покрывает все операции
  - UC-1: GetExecutionsByLabel(ctx, labelName)
  - UC-2: GetExecutionsByLabelWithValue(ctx, labelName, value)
  - UC-3: GetExecutionsByLabels(ctx, labels)
- [ ] Алгоритм использует пакетные операции (batch)