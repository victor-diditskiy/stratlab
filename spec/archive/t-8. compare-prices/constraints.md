# Ограничения: Сверка цен (t-8)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `cmd/app/compare_prices/main.go` — точка входа CLI-скрипта → AC-HAPPY.1
- ОБЯЗАН: `internal/store/price_comparer.go` — логика сравнения цен → AC-HAPPY.5, AC-HAPPY.6

### Компоненты
- ОБЯЗАН: CLI с флагами --from, --to → AC-ERR.1, AC-ERR.2, AC-ERR.3
- ОБЯЗАН: Функция сравнения свечей (match + compare) → AC-HAPPY.5
- ОБЯЗАН: Вывод результатов в консоль → AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4

### Тестирование
- ОБЯЗАН: Интеграционный тест с реальной БД → AC-HAPPY.*
- ОБЯЗАН: E2E тест для ошибок валидации → AC-ERR.*

## Область изменений
Создать: `cmd/app/compare_prices/main.go`, `internal/store/price_comparer.go`, `internal/store/price_comparer_test.go`
Изменить: `Makefile` (добавить цель для запуска compare_prices)
Не трогать: Остальные cmd/*, существующие store/*