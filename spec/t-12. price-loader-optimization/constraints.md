# Ограничения: Оптимизация загрузчика цен (t-12)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Domain: store → .claude/skills/domain/store.md
- Domain: console-app → .claude/skills/domain/console-app.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- **ОБЯЗАН**: `internal/price/provider/provider.go` — добавление PriceCandleStore, логика пропуска дат → AC-HAPPY.2
- **ОБЯЗАН**: `internal/price/loader/loader.go` — добавление SkippedDays, RequestCount в LoaderProgress → AC-HAPPY.1
- **ОБЯЗАН**: `internal/console/matador/progress.go` — обновление TickerState, отображение в реальном времени → AC-HAPPY.3
- **ОБЯЗАН**: `internal/console/matador/result.go` — обновление ResultScreen → AC-HAPPY.4
- **НЕ ДОЛЖЕН**: Изменять сигнатуру интерфейсов MoexProviderInterface и Loader — обратная совместимость

### Компоненты
- **ОБЯЗАН**: `PriceCandleStore` в `moexProvider` — для проверки загруженных дат → AC-HAPPY.2
- **ОБЯЗАН**: Счетчик `RequestCount` инкрементируется в `requestPricesWithRetry()` — включает все попытки → AC-HAPPY.1

### Тестирование
- **ОБЯЗАН**: Unit-тест для счетчика RequestCount в provider_test.go → AC-HAPPY.1
- **ОБЯЗАН**: Интеграционная проверка пропуска дат → AC-EDGE.1, AC-EDGE.2
- **ОБЯЗАН**: Проверка ошибки при недоступности БД → AC-ERR.1

## Область изменений
Создать: нет
Изменить:
- internal/price/provider/provider.go
- internal/price/loader/loader.go
- internal/console/matador/progress.go
- internal/console/matador/result.go
- internal/console/matador/model.go
Не трогать:
- internal/moex/exporter/exporter.go — низкоуровневый HTTP-клиент
- internal/store/price_candle_store.go — интерфейс уже есть