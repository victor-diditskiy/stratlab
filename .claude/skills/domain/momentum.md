# Domain skill: Momentum стратегия
_Для AI-агента. Обновлено: 2026-05-14_

## Суть домена
Торговая система, выбирающая топ-N акций по momentum-коэффициенту. Ребалансировка через заданный интервал дней.

## Ключевые сущности

### Momentum (таблица БД)
- Ticker: тикер акции
- Date: дата расчёта
- Ratio: период SMA (5/50, 10/100, 20/200)
- Value: значение momentum в процентах

### TradingConfig (конфиг ТС)
```go
type TradingConfig struct {
    // Common
    StartCapital         *float64       // стартовый капитал
    CommissionRate       *float64       // комиссия (0.00049 = 0.049%)
    Size                 int64          // кол-во акций на позицию
    DealType             deals.DealType // LongType или ShortType
    RebalanceDays        int            // интервал ребалансировки в днях

    // Momentum-специфичные
    MomentumRatio        MomentumRatioType // "5/50", "10/100", "20/200"
    MinMomentumValue     *float64        // мин. momentum для входа (5 = 5%)
    MaxMomentumValue     *float64        // макс. momentum для входа (40 = 40%)
    TopN                 int             // кол-во топ-акций для торговли
    UseVolatilityFilter  bool            // фильтр волатильности
    MinVolume            int64           // мин. объём

    // Blacklist
    Blacklist            []string        // исключённые тикеры
}
```

## Формула Momentum
```
Momentum = (SMA(short_period) - SMA(long_period)) / SMA(long_period) * 100
```
- 5/50 = (SMA(5) - SMA(50)) / SMA(50) * 100
- 10/100 = (SMA(10) - SMA(100)) / SMA(100) * 100
- 20/200 = (SMA(20) - SMA(200)) / SMA(200) * 100

## Конфиг (config/trading_systems/momentum.yaml)
```yaml
name: "momentum"
start_capital: 1_000_000
commission_rate: 0.00049  # 0.049%
size: 100                 # акций на позицию
deal_type: "long"
rebalance_days: 60

momentum_ratio: "20/200"
min_momentum_value: 5     # мин. 5%
max_momentum_value: 40    # макс. 40%
top_n: 10                 # топ-10 акций
use_volatility_filter: true
min_volume: 1000000

used_price_time_shift: "1m"
blacklist: []
```

## Где живёт код
| Компонент | Файл |
|-----------|------|
| ТС (исполнение) | internal/trading_system/momentum.go |
| Конфиг ТС | internal/trading_system/trading_system.go |
| Валидация | internal/trading_system/trading_system.go:Validate() |
| Конфиг YAML | config/trading_systems/momentum.yaml |
| Store (сущность) | internal/store/momentum.go |
| Store (фильтр) | internal/store/momentum_store.go |
| Калькулятор | internal/momentum/calculator.go |

## Алгоритм работы MomentumTS
1. Получить торговые даты из БД
2. Для каждого периода ребалансировки:
   - Получить топ-N акций по momentum (GetTopMomentumStocks)
   - Для каждой акции:
     - Получить цену входа (getEntryPrice)
     - Получить цену выхода (getExitPrice, с fallback до 30 дней назад)
     - Получить историю цен для расчёта MFE/MAE
     - Создать сделку через dealFactory
   - Начислить прибыль к капиталу
   - Перейти к следующей дате ребалансировки

## Грабли
- Деление на ноль, если SMA(long) = 0 — проверка внутри калькулятора
- Если нет данных SMA для нужных периодов — momentum не рассчитывается
- При отсутствии цены выхода — fallback до 30 дней назад
- MinMomentumValue/MaxMomentumValue задаются в процентах (не в долях)