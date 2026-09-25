# Checkpoint phase-6: Подключение к консольному приложению

## Выполненные задачи

### task-6.1: Флаг CLI для расчёта торговых дат
- ✅ Добавлен флаг `--calc-trading-dates` в main.go
- ✅ При указании флага запускается расчёт и приложение завершается

### task-6.2: Экран TradingDatesScreen
- ✅ Создан файл `internal/console/price_loader/trading_dates.go`
- ✅ Добавлен новый экран `ScreenTradingDates` в model.go
- ✅ Добавлен пункт меню "Рассчитать торговые даты"
- ✅ Calculator передаётся в модель через `NewModelWithTradingDates`

## Критерии checkpoint

| Критерий | Статус |
|----------|--------|
| Флаг --calc-trading-dates работает | ✅ |
| Экран торговых дат доступен из меню | ✅ |
| Тесты проходят | ✅ |

## Изменённые файлы

- `cmd/app/price_loader/main.go` — добавлен флаг и передача Calculator
- `internal/console/price_loader/model.go` — добавлен экран ScreenTradingDates
- `internal/console/price_loader/trading_dates.go` — новый файл
- `internal/console/price_loader/tickers.go` — добавлен пункт меню

## Примечание

Требования были изменены с 1m на 1d (только таймфрейм 1d).