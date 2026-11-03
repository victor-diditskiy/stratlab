# Реализовать Feature importance с Pareto-подходом

## Реализацию разместить в файле cmd/app/feature_importance/main.go

## Ключеные параметры по которым должен выполняться анализ

* start_window_time
* end_window_time
* open_deal_time
* close_deal_time
* long_threshold
* short_threshold
* close_before_weekend
* take_profit
* stop_loss


## Ключеные метрики для который выполняется анализ с Pareto-подходом

* profit_factor
* deal_count
* max_drawdown_percent
* avg_profit_percent
* win_percent
* max_consecutive_loses
* avg_win_percent
* avg_lose_percent

## Для анализа данных использовать github.com/malaschitz/randomForest

### Изменить время каждого выполнения Feature importance и вывести на экран с названием соответствующей метрики

## Необходимо запросить все прогоны для ТС FuturesUniversalClassic и сформировать матрицу параметров

### Для каждого прогона необходимо распарсить idempotencyKey, и достать из него ключевые параметры, которые подставить в матрицу

### Изменить время выполнения формирование матрицы и вывести на экран

## Выполнить анализ для каждом метрики и сформировать карту влиятельности параметров в зависимости от метрики

## Вывести карту на экран