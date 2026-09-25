# Ограничения: Метки прогонов (t-19)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- **ОБЯЗАН**: `internal/store/execution_label.go` — сущности → AC-10,11,12
- **ОБЯЗАН**: `internal/store/execution_label_store.go` — отдельная структура ExecutionLabelStore → AC-20-24, AC-30-32
- **ОБЯЗАН**: `internal/store/execution_label_parser.go` — парсинг idempotencyKey → AC-40,41,42
- **ОБЯЗАН**: `internal/store/execution_label_store_test.go` — интеграционные тесты
- **ОБЯЗАН**: 3 отдельные миграции → AC-1, AC-2, AC-3, AC-1.1

### Компоненты
- **ОБЯЗАН**: ExecutionLabelStore — отдельная структура (НЕ вложенная в Store, по аналогии с DealStore, ReportStore, ExecutionStore) → AC-50
- **ОБЯЗАН**: Конструктор NewExecutionLabelStore(db *sql.DB) *ExecutionLabelStore
- **ОБЯЗАН**: Пакетные операции (batch) для вставки меток и связей → AC-21,23,24
- **ОБЯЗАН**: Интерфейс ExecutionLabelStoreInterface с методами из requirements.md
- **ОБЯЗАН**: GetOrCreateLabelValuesBatch принимает map[labelID]string (ключ = ID метки!) → AC-23

### Интеграция
- **ОБЯЗАН**: Вызов алгоритма связывания меток в ExecutionStore при создании прогона → AC-51, AC-52
- **ОБЯЗАН**: Двухэтапный алгоритм: сначала GetOrCreateLabelsBatch, потом GetOrCreateLabelValuesBatch → AC-52

### Тестирование
- **ОБЯЗАН**: Интеграционные тесты с реальной БД → AC-20,21,21.1,23,30,31,32,40,42

## Область изменений

Создать:
- `internal/store/execution_label.go` — сущности
- `internal/store/execution_label_store.go` — ExecutionLabelStore
- `internal/store/execution_label_parser.go` — парсер
- `internal/store/execution_label_store_test.go` — интеграционные тесты
- `migrations/20260608000001_create_execution_labels.sql`
- `migrations/20260608000002_create_execution_label_values.sql`
- `migrations/20260608000003_create_execution_label_bindings.sql`

Изменить:
- `internal/store/execution.go` — добавить вызов связывания меток при создании прогона

Не трогать:
- internal/store/store.go — НЕ добавлять ExecutionLabels поле
- Существующие таблицы и данные
- Collector-пакеты
- Внешние сервисы