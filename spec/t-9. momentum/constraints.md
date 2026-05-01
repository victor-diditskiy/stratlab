# Ограничения: Расчёт и сохранение momentum (t-9)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

**Создать:**
- `internal/momentum/calculator.go` — расчёт momentum → AC-HAPPY.1, AC-HAPPY.5
- `internal/momentum/calculator_test.go` — тесты калькулятора → AC-HAPPY.5
- `internal/store/momentum_store.go` — сохранение в БД → AC-HAPPY.2
- `internal/store/momentum_store_test.go` — тесты store → AC-HAPPY.2, AC-HAPPY.3
- `internal/store/mocks/momentum_store_mock.go` — мок для тестов (gomock) → testing
- `migrations/YYYYMMDDHHMMSS_momentum_table.sql` — миграция таблицы → AC-ERR.2

**Изменить:**
- `internal/store/struct.go` — добавить сущность Momentum → AC-HAPPY.2
- `cmd/app/matador/main.go` — добавить экран Momentum → AC-HAPPY.4
- `internal/console/menu/menu.go` — добавить пункт меню → AC-HAPPY.4

### Компоненты

**MomentumCalculator** (новый интерфейс/структура):
- Вход: данные из SMAStore
- Выход: срез Momentum
- Методы: Calculate(ticker string, smaData []SMA) ([]Momentum, error)

**MomentumStore** (новый интерфейс/структура):
- Интерфейс для работы с таблицей momentum
- Методы: SaveMomentumBatch(ctx, []Momentum), GetExistingKeys(ticker) (map[string]bool, error)

**MomentumEntity** (сущность в struct.go):
- Поля: Ticker, Datetime, Date, Key (period1/period2), Value
- PK: ticker + datetime + key

### Тестирование
- Unit: расчёт формулы momentum, обработка граничных случаев → AC-HAPPY.5, AC-EDGE.1
- Integration: сохранение/чтение из БД, идемпотентность → AC-HAPPY.2, AC-HAPPY.3, AC-EDGE.1, AC-EDGE.2
- E2E: экран консоли → AC-HAPPY.4

## Область изменений

**Создать:**
- internal/momentum/ (новый пакет)
- internal/store/momentum_store.go
- internal/store/mocks/momentum_store_mock.go
- migrations/*_momentum_table.sql

**Изменить:**
- internal/store/struct.go
- cmd/app/matador/main.go
- internal/console/menu/menu.go

**Не трогать:**
- internal/sma/ — уже реализовано в t-7
- internal/finam/, internal/moex/ — не относится к задаче
- other store files — только добавить новый

### Документация
- Создать `.claude/skills/domain/momentum.md` — доменный скилл
- Обновить `CONSOLE.md` — добавить описание экрана Momentum