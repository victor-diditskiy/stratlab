# Domain skill: Momentum стратегия
_Для AI-агента. Обновлено: 2026-04-08_

## Суть домена
Расчёт momentum-коэффициентов и сигналов для торговой стратегии на основе SMA (Simple Moving Average).

## Ключевые сущности

### MomentumKoefs
- SMA5to50: отношение SMA 5 дней к SMA 50 дней
- SMA10to100: отношение SMA 10 дней к SMA 100 дней
- SMA20to200: отношение SMA 20 дней к SMA 200 дней (ключевой)
- KoefSma5ToSma20: отношение SMA 5 к SMA 20

### MomentumPrice
- Расчёт profit для периодов: 7d, 14d, 30d, 90d, 180d
- Поля: OpeningDate, OpenPrice, ClosePrice, Profit

## Формулы
```go
// SMA — Simple Moving Average
// Коэффициент = SMA(short) / SMA(long)
// Buy сигнал: SMA20 > SMA200 (коэффициент > 1)
```

## Usecase-ы
| Usecase | Что делает | Ограничение |
|---------|-----------|-------------|
| CalculateKoefs | Расчёт коэффициентов SMA | Требует historical prices |
| CalculatePrices | Расчёт profit по периодам | После сигнала buy |
| SaveResults | Сохранение в БД | Требует БД |

## Где живёт код
- Store: internal/store/momentum.go, store.go
- Точка входа: cmd/momentum/classic/main.go

## Грабли
- Данные должны быть отсортированы по datetime ASC
- Пропускать записи с nil SMA (недостаточно данных)
- Периоды отсчитываются от даты сигнала