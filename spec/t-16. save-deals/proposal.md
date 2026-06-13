# Персистентное сохранение сделок

Необходимо сохранять прогоны ТС и связанные с ней сделки в БД.

## Сущности

### TradingSystemExecution

Прогон торговой системы — один запуск с конкретным конфигом.

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | primary key |
| ts_name | VARCHAR(50) | Название ТС: "Momentum", "DivFarming", "simple" |
| idempotency_key | TEXT | Ключ идемпотентности (уникальный индекс) |
| from_date | DATE | Дата начала прогона (из конфига) |
| to_date | DATE | Дата окончания прогона (из конфига) |
| total_deals | INT | Количество сделок |
| profit_rel | DECIMAL | Общая прибыль |
| created_at | TIMESTAMP | Время создания |

### Deal

Сделка — отдельная операция купле-продажи ценной бумаги или производной.

| Поле | Тип       | Описание |
|------|-----------|----------|
| id | UUID      | primary key |
| execution_id | UUID      | Ссылка на TradingSystemExecution (FK) |
| ticker | TEXT      | Тикер |
| deal_type | TEXT      | "long", "short" |
| in_date | TIMESTAMP | Дата входа |
| out_date | TIMESTAMP | Дата выхода |
| in_price_candle_id | UUID      | Ссылка на свечу входа (price_candles.id) |
| out_price_candle_id | UUID      | Ссылка на свечу выхода (price_candles.id) |
| size | BIGINT    | Размер позиции |
| commission | DECIMAL   | Комиссия |
| profit_single | DECIMAL   | P/L на акцию |
| profit | DECIMAL   | Общий P/L |
| profit_rel | DECIMAL   | P/L в процентах |
| mfe | DECIMAL   | Maximum Favorable Excursion |
| mfe_single | DECIMAL   | MFE на акцию |
| mfe_rel | DECIMAL   | MFE в процентах |
| mfe_date | TIMESTAMP | Дата достижения MFE |
| mae | DECIMAL   | Maximum Adverse Excursion |
| mae_single | DECIMAL   | MAE на акцию |
| mae_rel | DECIMAL   | MAE в процентах |
| mae_date | TIMESTAMP | Дата достижения MAE |
| daily_mfe | JSONB     | Массив MFE по дням |
| daily_mae | JSONB     | Массив MAE по дням |
| slippage | DECIMAL   | Проскальзывание (total) |
| slippage_rel | DECIMAL   | Проскальзывание в % |
| slippage_in | DECIMAL   | Проскальзывание на входе |
| slippage_out | DECIMAL   | Проскальзывание на выходе |
| created_at | TIMESTAMP | Время создания |

## Ключ идемпотентности

Формат: `key1=val1;key2=val2;key3.subkey1=val3.1`

Ключ формируется из конфига ТС. Все параметры конфига, влияющие на результат прогона, должны быть включены.

### Пример для MomentumConfig

```
start_capital=1000000;commission_rate=0.001;size=100;deal_type=long;
rebalance_days=20;momentum_ratio=10/100;min_momentum_value=0.1;
top_n=10;used_price_time_shift=1h;from_date=2024-01-01;to_date=2024-12-31
```

### Пример для DivFarmingConfig

```
start_capital=1000000;commission_rate=0.001;allocation_per_position=0.5;
filter_by_broker=alfa;open_after_cut_off_days=1;keep_period=30;
entry_candle=1;exit_candle=1;from_date=2024-01-01;to_date=2024-12-31
```

## Формирование ключа

```go
func generateIdempotencyKey(config any) (string, error) {
    // Используем reflect для обхода полей структуры
    // Вложенные структуры (например, StartCapital) разворачиваем через точку
    // nil-значения пропускаем
    // Сортируем ключи для детерминированности
}
```

## Логика сохранения

### Опция включения сохранения

В каждой ТС добавить конфиг `enable_saving_deals bool`:

```go
type MomentumConfig struct {
    // ... existing fields
    EnableSavingDeals bool `yaml:"enable_saving_deals"`
}
```

По умолчанию `false` — сохранение отключено.

### Упрощённая логика — сохранение только при успешном расчёте сделок:

1. Сгенерировать `idempotency_key` из конфига
2. Проверить в БД: существует ли Execution с таким ключом
   - **Если существует**: использовать существующий execution_id, перезаписать сделки
   - **Если не существует**: создать новый Execution
3. После успешного расчёта сделок:
   - Удалить старые сделки для этого execution_id (если были)
   - Сохранить новые сделки с execution_id
   - Обновить Execution: total_deals, profit_rel

## Интеграция с существующим кодом

### Option A: Расширение DealFactory

Добавить в `DealFactory` метод для установки `execution_id`:

```go
type DealFactory interface {
    // ... existing methods
    WithExecutionID(id string) DealFactory
}
```

### Option B: Отдельный репозиторий

Создать отдельный слой для работы с Execution и Deals:

```go
type ExecutionRepository interface {
    FindByIdempotencyKey(ctx context.Context, key string) (*TradingSystemExecution, error)
    Create(ctx context.Context, execution *TradingSystemExecution) (*TradingSystemExecution, error)
    Update(ctx context.Context, execution *TradingSystemExecution) error
}

type DealRepository interface {
    CreateBatch(ctx context.Context, deals []*Deal) error
    FindByExecutionID(ctx context.Context, execID string) ([]*Deal, error)
}
```

### Интеграция в TradingSystem.Execute

```go
func (mts *MomentumTS) Execute(ctx context.Context, tickers []string, from, to time.Time) ([]*deals.Deal, error) {
    // Добавить даты в конфиг для генерации ключа
    mts.config.FromDate = &from
    mts.config.ToDate = &to

    // Найти или создать Execution
    exec, err := executionRepo.FindOrCreate(ctx, mts.config)
    if err != nil {
        return nil, err
    }

    // Передать execution_id в factory или сохранять отдельно
    mts.dealFactory.WithExecutionID(exec.ID)

    // ... существующая логика
}
```

## Миграции (DDL)

```sql
-- trading_system_executions
CREATE TABLE trading_system_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ts_name VARCHAR(50) NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    config_hash VARCHAR(64) NOT NULL,
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'running',
    total_deals INT DEFAULT 0,
    profit_rel DECIMAL(18, 2) DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_executions_idempotency_key ON trading_system_executions(idempotency_key);

-- deals
CREATE TABLE deals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL REFERENCES trading_system_executions(id),
    ticker VARCHAR(20) NOT NULL,
    deal_type VARCHAR(10) NOT NULL,
    in_date TIMESTAMP NOT NULL,
    out_date TIMESTAMP NOT NULL,
    in_price_candle_id UUID REFERENCES price_candles(id),
    out_price_candle_id UUID REFERENCES price_candles(id),
    size BIGINT NOT NULL,
    commission DECIMAL(18, 4) DEFAULT 0,
    profit_single DECIMAL(18, 4) DEFAULT 0,
    profit DECIMAL(18, 2) DEFAULT 0,
    profit_rel DECIMAL(8, 4) DEFAULT 0,
    mfe DECIMAL(18, 2) DEFAULT 0,
    mfe_single DECIMAL(18, 4) DEFAULT 0,
    mfe_rel DECIMAL(8, 4) DEFAULT 0,
    mfe_date TIMESTAMP,
    mae DECIMAL(18, 2) DEFAULT 0,
    mae_single DECIMAL(18, 4) DEFAULT 0,
    mae_rel DECIMAL(8, 4) DEFAULT 0,
    mae_date TIMESTAMP,
    daily_mfe JSONB,
    daily_mae JSONB,
    slippage DECIMAL(18, 2) DEFAULT 0,
    slippage_rel DECIMAL(8, 4) DEFAULT 0,
    slippage_in DECIMAL(18, 2) DEFAULT 0,
    slippage_out DECIMAL(18, 2) DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_deals_execution_id ON deals(execution_id);
CREATE INDEX idx_deals_ticker ON deals(ticker);
```

## Репозитории

Создать в `internal/store/`:

```
internal/store/
    execution.go       # TradingSystemExecution CRUD
    execution_test.go
    deal.go            # Deal CRUD
    deal_test.go
```

## Вопросы

- [x] Только конфиг в Execution — без тикеров
- [x] Идемпотентность зависит только от конфига
- [x] Хранить рассчитанные значения + ссылки на свечи
- [x] 1:N (execution → deals)
- [x] from_date/to_date — часть конфига
- [x] При изменении конфига — новый execution