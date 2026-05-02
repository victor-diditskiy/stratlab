# Ограничения: Загрузка дивидендов с smart-lab.ru (t-10)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- ОБЯЗАН: `migrations/YYYYMMDDHHMMSS_planned_dividends.sql` — миграция для таблицы planned_dividends → AC-HAPPY.2
- ОБЯЗАН: `config/dividends.yaml` — конфигурация для загрузчика дивидендов → AC-HAPPY.1
- ОБЯЗАН: `internal/store/struct.go` — добавление структуры Dividend → AC-HAPPY.2
- ОБЯЗАН: `internal/store/dividend.go` — интерфейс DividendStore → AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: `internal/store/mocks/dividend_store_mock.go` — мок через gomock → AC-HAPPY.1
- ОБЯЗАН: `internal/store/dividend_store.go` — реализация методов → AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: `internal/store/dividend_store_test.go` — интеграционные тесты → AC-HAPPY.2, AC-HAPPY.3, AC-ERR.3
- ОБЯЗАН: `internal/dividend/planner/loader.go` — HTTP-загрузка страницы → AC-HAPPY.1
- ОБЯЗАН: `internal/dividend/planner/loader_test.go` — интеграционный тест с тестовым HTTP-сервером → AC-HAPPY.1, AC-ERR.1
- ОБЯЗАН: `internal/dividend/planner/parser.go` — интерфейс DividendParser и парсинг HTML → AC-HAPPY.1
- ОБЯЗАН: `internal/dividend/planner/parser_test.go` — unit тест парсера с testdata/dividends.html → AC-HAPPY.1, AC-EDGE.1-4, AC-ERR.2, AC-ERR.2.1
- ОБЯЗАН: `internal/dividend/planner/mocks/parser_mock.go` — мок парсера через gomock → AC-HAPPY.1
- ОБЯЗАН: `internal/dividend/planner/planner.go` — оркестратор → AC-HAPPY.1
- ОБЯЗАН: `internal/dividend/planner/planner_test.go` — unit тест planner с моком парсера → AC-HAPPY.1, AC-EDGE.5, AC-EDGE.6
- ОБЯЗАН: `internal/console/common/types.go` — добавить CommandLoadPlannedDividends → AC-HAPPY.4
- ОБЯЗАН: `internal/console/menu/menu.go` — добавить пункт меню "Загрузка дивидендов" → AC-HAPPY.4
- ОБЯЗАН: `internal/console/dividends/` — экран консольного приложения → AC-HAPPY.4
- НЕ ДОЛЖЕН: изменять существующие структуры store без необходимости

### Компоненты

- ОБЯЗАН: структура `Dividend` с полями: Ticker, CompanyName, Amount, Currency, CutOffDate, PaymentDate, LastTradingDate, Quarter → AC-HAPPY.1
- ОБЯЗАН: методы на Store: `SaveDividends`, `GetDividendsByTicker`, `GetUpcomingDividends` → AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: HTTP-загрузчик с таймаутом и retry → AC-ERR.1

### Тестирование

- ОБЯЗАН: unit тест парсера с testdata/dividends.html → AC-HAPPY.1, AC-EDGE.1-4, AC-ERR.2, AC-ERR.2.1
- ОБЯЗАН: интеграционный тест store с реальной БД → AC-HAPPY.2, AC-HAPPY.3, AC-ERR.3

## Область изменений

Создать:
- migrations/YYYYMMDDHHMMSS_planned_dividends.sql
- config/dividends.yaml
- internal/store/dividend.go (интерфейс)
- internal/store/mocks/dividend_store_mock.go (gomock мок)
- internal/store/dividend_store.go (реализация)
- internal/store/dividend_store_test.go (интеграционные тесты)
- internal/dividend/planner/loader.go
- internal/dividend/planner/parser.go
- internal/dividend/planner/planner.go
- internal/console/dividends/*.go (экран для консоли)

Изменить:
- internal/store/struct.go — добавить Dividend

Не трогать:
- existing store implementations
- existing collectors