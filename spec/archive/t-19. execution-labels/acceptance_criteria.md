# Критерии приёмки: Метки прогонов (t-19)

## БД (3 отдельные миграции, см. requirements.md "Схема данных")

- [x] AC-1: Миграция 1: Таблица `execution_labels` создана с полями id (UUID), name (VARCHAR(100) UNIQUE), created_at
- [x] AC-1.1: Индекс `idx_execution_labels_name` на поле name для быстрого поиска
- [x] AC-4: Уникальный индекс на execution_labels.name
- [x] AC-2: Миграция 2: Таблица `execution_label_values` создана с полями id (UUID), label_id (FK), value (TEXT), created_at
- [x] AC-5: Уникальный составной индекс на execution_label_values(label_id, value)
- [x] AC-3: Миграция 3: Таблица `execution_label_bindings` создана с полями execution_id (FK), label_value_id (FK), created_at
- [x] AC-6: Уникальный составной индекс на execution_label_bindings(execution_id, label_value_id)
- [x] AC-7: Внешние ключи: label_id → execution_labels, execution_id → trading_system_executions, label_value_id → execution_label_values

## Go-сущности (см. requirements.md "Сущности Go")

- [x] AC-10: ExecutionLabel с полями ID (string), Name (string), CreatedAt (time.Time)
- [x] AC-11: ExecutionLabelValue с полями ID (string), LabelID (string), Value (string), CreatedAt (time.Time)
- [x] AC-12: ExecutionLabelBinding (публичный интерфейс) с полями Execution (*TradingSystemExecution), LabelValue (*ExecutionLabelValue), CreatedAt (time.Time)
- [x] AC-12.1: ExecutionLabelBindingRaw (внутренняя структура для БД) с полями ExecutionID (string), LabelValueID (string), CreatedAt (time.Time)

## ExecutionLabelStore (отдельная структура, не вложенная в Store)

- [x] AC-50: Структура ExecutionLabelStore с полем db *sql.DB
- [x] AC-50.1: Конструктор NewExecutionLabelStore(db *sql.DB) *ExecutionLabelStore

## Store-методы (см. requirements.md "Интерфейс хранилища")

- [x] AC-20: GetOrCreateLabel(ctx, name) — получить или создать метку
- [x] AC-21: GetOrCreateLabelsBatch(ctx, names) — пакетное получение/создание меток, возвращает map[labelName]*ExecutionLabel
- [x] AC-21.1: GetLabelByName(ctx, name) — получить метку по имени (без создания)
- [x] AC-22: GetOrCreateLabelValue(ctx, labelID, value) — получить или создать значение метки
- [x] AC-23: GetOrCreateLabelValuesBatch(ctx, labelValues) — пакетное получение/создание значений, labelValues: map[labelID]string (ключ = ID метки!)
- [x] AC-24: BindLabelValuesBatch(ctx, executionID, labelValueIDs) — пакетное создание связей

## Поиск (UC-1, UC-2, UC-3)

- [x] AC-30: GetExecutionsByLabel(ctx, labelName) — поиск по метке (любое значение) — UC-1
- [x] AC-31: GetExecutionsByLabelWithValue(ctx, labelName, value) — поиск по метке со значением — UC-2
- [x] AC-32: GetExecutionsByLabels(ctx, labels) — поиск по комбинации меток — UC-3, labels: map[string]string

## Парсинг (см. requirements.md "Алгоритм создания прогона с метками")

- [x] AC-40: Парсинг idempotencyKey в формате key=value;key2=value2 → map[string]string
- [x] AC-41: Поддержка вложенных параметров key.subkey → key.subkey=value
- [x] AC-42: Пропуск пустых значений (key=) — не создавать метку для таких параметров

## Интеграция

- [x] AC-51: ExecutionStore при создании прогона вызывает алгоритм связывания меток
- [x] AC-52: Алгоритм реализует двухэтапное получение: сначала метки (GetOrCreateLabelsBatch), потом значения (GetOrCreateLabelValuesBatch с labelID как ключом)

## Тестирование

- [x] AC-60: Интеграционные тесты для всех методов ExecutionLabelStore
- [x] AC-61: Интеграционные тесты для парсера idempotencyKey
- [x] AC-62: Финальные интеграционные тесты для всего флоу