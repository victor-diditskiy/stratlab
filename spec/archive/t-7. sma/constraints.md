# Ограничения: Расчет SMA (t-7)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: internal/sma/calculator.go — компонент расчёта SMA → AC-HAPPY.1, AC-HAPPY.2
- ОБЯЗАН: internal/store/sma_store.go — стор для сохранения SMA в БД → AC-HAPPY.1, AC-HAPPY.6
- ОБЯЗАН: internal/store/struct.go — тип Period (type Period string), структура Sma → AC-ARCH.1, AC-EDGE.3
- ОБЯЗАН: internal/console/price_loader/sma_screen.go — экран расчёта SMA → AC-HAPPY.4
- ОБЯЗАН: migrations/*_sma_table.sql — миграция для таблицы sma → AC-HAPPY.1
- ОБЯЗАН: .claude/skills/domain/sma.md — доменный скилл → AC-ARCH.2

### Компоненты
- ОБЯЗАН: SMACalculator с методом Calculate(tickers []string, tfs []string, periods []Period) (Statistic, error) → AC-HAPPY.5
- ОБЯЗАН: Statistic{ TickersCount int, SMACount int, Duration time.Duration, Errors []TickerError } → AC-HAPPY.5
- ОБЯЗАН: SMAStore с методами SaveBatch, GetPricesByFilter, GetSMAByTicker → AC-HAPPY.1, AC-HAPPY.3, AC-HAPPY.6
- ОБЯЗАН: Мапа идемпотентности: map[string]bool, ключ = "{date}-{timeframe}-{period}" → AC-HAPPY.3
- ОБЯЗАН: Параллельная обработка тикеров через горутины → AC-HAPPY.2

### Тестирование
- ОБЯЗАН: Интеграционный тест SMACalculator с реальной БД → AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: Интеграционный тест батчинга (много записей) → AC-HAPPY.6, AC-EDGE.2
- ОБЯЗАН: Интеграционный тест обработки ошибок → AC-ERR.1, AC-ERR.2
- ОБЯЗАН: E2E тест экрана SMA → AC-HAPPY.4

## Область изменений
Создать:
- internal/sma/calculator.go
- internal/store/sma_store.go
- internal/store/struct.go (добавить Period, Sma)
- internal/console/price_loader/sma_screen.go
- .claude/skills/domain/sma.md

Изменить:
- internal/console/price_loader/menu.go — добавить переход на SMAScreen
- internal/console/price_loader/model.go — добавить SMAScreen, ScreenSMACalculate

Не трогать:
- internal/price/* — существующая логика цен
- internal/store/price_candle_store.go — структура цен