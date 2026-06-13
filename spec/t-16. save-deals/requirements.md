# Требования: Персистентное сохранение сделок (t-16)

## Резюме задачи

Реализовать персистентное хранение прогонов торговой системы и связанных сделок в PostgreSQL. Обеспечить идемпотентность — при повторном запуске с тем же конфигом возвращать существующий результат.

## Уточнения

**[Q]**: При повторном запуске с уже существующим completed execution что делать?
**[A]**: Завершаем выполнение, сообщаем что результат уже есть.

**[Q]**: Какой вариант интеграции выбрать?
**[A]**: DealFactory (Option A) — добавить метод WithExecutionID().

**[Q]**: Нужен ли config_hash?
**[A]**: Удалить config_hash, оставляем только idempotency_key.

## Финальные требования

### 1. Сущности БД

**TradingSystemExecution** — прогон ТС:
- id (UUID, PK)
- ts_name (VARCHAR) — "Momentum", "DivFarming", "simple"
- idempotency_key (TEXT, UNIQUE) — ключ идемпотентности
- from_date (DATE)
- to_date (DATE)
- total_deals (INT)
- profit_rel (DECIMAL)
- created_at (TIMESTAMP)

**Deal** — сделка:
- id (UUID, PK)
- execution_id (UUID, FK)
- ticker (VARCHAR)
- deal_type (VARCHAR) — "long", "short"
- in_date (TIMESTAMP)
- out_date (TIMESTAMP)
- in_price_candle_id (UUID, nullable)
- out_price_candle_id (UUID, nullable)
- size (BIGINT)
- commission (DECIMAL)
- profit_single (DECIMAL)
- profit (DECIMAL)
- profit_rel (DECIMAL)
- mfe (DECIMAL)
- mfe_single (DECIMAL)
- mfe_rel (DECIMAL)
- mfe_date (TIMESTAMP)
- mae (DECIMAL)
- mae_single (DECIMAL)
- mae_rel (DECIMAL)
- mae_date (TIMESTAMP)
- daily_mfe (JSONB)
- daily_mae (JSONB)
- slippage (DECIMAL)
- slippage_rel (DECIMAL)
- slippage_in (DECIMAL)
- slippage_out (DECIMAL)
- created_at (TIMESTAMP)

### 2. Генерация idempotency_key

Формат: `key1=val1;key2=val2;key3.subkey1=val3.1`

Правила:
- В структуры конфигов добавить метод GenerateKey, в котором задается определенная последовательность ключей и их значений
- Вложенные структуры разворачивать через точку
- nil-значения пропускать

Пример для Momentum:
```
start_capital=1000000;commission_rate=0.001;size=100;deal_type=long;
rebalance_days=20;momentum_ratio=10/100;min_momentum_value=0.1;
top_n=10;used_price_time_shift=1h;from_date=2024-01-01;to_date=2024-12-31
```

### 3. Логика сохранения

**Упрощённая логика** — сохранение выполняется только при успешном расчёте сделок:

1. Сгенерировать idempotency_key из конфига
2. Проверить в БД: существует ли Execution с таким ключом
   - Если существует — использовать существующий, перезаписать сделки
   - Если не существует — создать новый Execution
3. После успешного расчёта сделок:
   - Удалить старые сделки для этого execution_id (если были)
   - Сохранить новые сделки с execution_id
   - Обновить Execution: total_deals=COUNT(deals), profit_rel=SUM(deals.profit_rel)

### 4. Интеграция с DealFactory

Расширить интерфейс DealFactory:
```go
type DealFactory interface {
    // существующие методы
    WithExecutionID(id string) DealFactory
}
```

### 5. Миграции

Создать миграции:
- trading_system_executions (с индексом на idempotency_key)
- deals (с индексом на execution_id и ticker)

### 6. Репозитории

Создать в internal/store/:
- execution.go (Execution CRUD)
- deal.go (Deal CRUD)

### 7. Опция включения сохранения

В конфиг каждой ТС добавить поле `enable_saving_deals bool`:
- По умолчанию `false` — сохранение отключено
- При `true` — выполняется сохранение Execution и Deals в БД

### 8. Сохранение сделок в каждой ТС

Добавить вызов сохранения сделок в каждой ТС:
- MomentumTS — config/trading_systems/momentum.yaml
- DivFarmingTS — config/trading_systems/div_farming.yaml
- SimpleTS — config/trading_systems/simple.yaml
- FuturesSimpleTS — config/trading_systems/futures_simple.yaml

Каждая ТС проверяет `config.EnableSavingDeals` и при true сохраняет сделки.

## Область изменений

- Домены: store, trading_system
- Зависимости от других сервисов: нет
- Новые файлы: internal/store/execution.go, internal/store/deal.go
- Изменения: DealFactory, MomentumTS, DivFarmingTS, SimpleTS