# Domain skill: Momentum стратегия
_Для AI-агента. Обновлено: 2026-05-01_

## Суть домена
Расчёт momentum-коэффициентов для торговой стратегии на основе SMA (Simple Moving Average).
Momentum = (SMA(short_period) - SMA(long_period)) / SMA(long_period) * 100 (в процентах)

## Ключевые сущности

### Momentum (таблица БД)
- TickerID: тикер
- Date: дата
- Code: код периода (5/50, 10/100, 20/200)
- Value: значение momentum

### Периоды SMA
- Короткие: 5, 10, 20 дней
- Длинные: 50, 100, 200 дней
- Пары momentum: 5/50, 10/100, 20/200

## Формулы
```go
// Momentum = (SMA(short_period) - SMA(long_period)) / SMA(long_period) * 100
// Результат в процентах
// 5/50 = (SMA(5) - SMA(50)) / SMA(50) * 100
// 10/100 = (SMA(10) - SMA(100)) / SMA(100) * 100
// 20/200 = (SMA(20) - SMA(200)) / SMA(200) * 100
```

## Интерфейс
```go
type MomentumCalculatorInterface interface {
    CalculateMomentum(ctx context.Context) (MomentumStatistic, error)
}
```

## Где живёт код
- Калькулятор: internal/momentum/calculator.go
- Тесты: internal/momentum/calculator_test.go
- Интерфейс: internal/momentum/calculator.go
- Мок: internal/momentum/mocks/momentum_calculator_mock.go
- Store: internal/store/momentum_store.go
- Консоль: internal/console/momentum/screen.go

## Грабли
- Если нет данных SMA для нужных периодов — momentum не рассчитывается
- Деление на ноль, если SMA(long) = 0 — проверка внутри calculateMomentumForDates
- Требует предварительного расчёта SMA (через SMA калькулятор)