# Ограничения: Получение 1-минутных цен с MOEX (t-2. get-1m-prices)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/price/provider/provider.go` — функция Get1MPrices(ticker, from, to, securityType) → []store.PriceCandle → AC-HAPPY.1, AC-HAPPY.2
- ОБЯЗАН: `internal/price/provider/converter.go` — конвертация MoexCandlesResponse в []store.PriceCandle → AC-HAPPY.4
- НЕ ДОЛЖЕН: дублировать логику запросов из internal/moex — использовать существующий exporter

### Компоненты
- ОБЯЗАН: публичная функция `Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error)` → AC-HAPPY.1, AC-HAPPY.2
- ОБЯЗАН: валидация входных: ticker != "", from < to → AC-HAPPY.5, AC-ERR.4, AC-ERR.5
- ОБЯЗАН: обработка пагинации (цикл по offset с шагом 500) → AC-HAPPY.3
- ОБЯЗАН: фильтрация дубликатов по datetime (map[time.Time]bool) → AC-EDGE.3
- ОБЯЗАН: сортировка по Datetime (ascending) → AC-HAPPY.6
- ОБЯЗАН: retry до 10 раз при сетевых ошибках → AC-HAPPY.7
- ОБЯЗАН: заполнение поля Date → AC-EDGE.4

### Тестирование
- ОБЯЗАН: интеграционный тест с реальным MOEX API → AC-HAPPY.1, AC-HAPPY.2
- ОБЯЗАН: тест на пагинацию (mock или реальный API с >500 записями) → AC-HAPPY.3
- ОБЯЗАН: тест на пустой результат → AC-EDGE.1

## Область изменений
Создать:
- `internal/price/provider/provider.go`
- `internal/price/provider/converter.go` (или в том же файле)
- `internal/price/provider/provider_test.go`

Изменить:
- `internal/store/struct.go` — проверить наличие поля Timeframe в PriceCandle

Не трогать:
- `internal/moex/collector/collector.go` — существующая логика работает
- `internal/moex/exporter/exporter.go` — переиспользовать
- `internal/moex/parser/parser.go` — переиспользовать для Price1m, но нужен отдельный парсинг для PriceCandle (другие поля)