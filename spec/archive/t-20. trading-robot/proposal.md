# Инфраструктура вокруг торгового робота

## Цель

Создание инфраструктуры вокрук движка робота и стратерии

### Требования

1. Вести историю открытия и закрытия позиций для каждого робота
2. Вести историю запуска роботов
3. Корректно обрабатывать перезапуск робота, продолжая стратегию с учетом открытой позиции
4. Сохранять логи движка и стратегии в лог-файл с ротацией
5. Обеспечить мониторинг состояния роботов и метрик торговли
6. Реализовать механизм восстановления после сбоев

### 



## Существующее решение

### Engine

Существует движок Engine запуска стратегий в торговом роботе - internal/trading_system/engine/engine.go

Движок поддерживает работу со стратегией, реализующей интерфейс Strategy - internal/trading_system/engine/strategy.go

### FuturesUniversalClassic

Реализация стратегии - internal/trading_system/strategies/futures/universal_classic/universal_classic.go

## Доработки Strategy

```golang
package engine

import "context"

type Strategy interface {
    // Init инициализирует стратегию перед началом торговли
    Init(ctx context.Context, config map[string]any) error
    
    // OnTick вызывается при поступлении нового тика/свечи
    OnTick(ctx context.Context, data *MarketData) error
    
    // OnPositionUpdate вызывается при изменении позиции
    OnPositionUpdate(ctx context.Context, position *Position) error
    
    // Shutdown вызывается при остановке движка
    Shutdown(ctx context.Context) error
    
    // Name возвращает название стратегии
    Name() string
}
```

## Хранение данных

### Таблица robots

Хранит информацию о зарегистрированных торговых роботах.

```sql
CREATE TABLE robots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    strategy_type TEXT NOT NULL, -- 'futures_universal_classic', 'spot_grid', etc.
    symbol TEXT NOT NULL,        -- 'SiH6@RTSX', 'BRH6@RTSX', 'SBER@MISX', etc.
    exchange TEXT NOT NULL default 'moex', -- 'moex'
    status TEXT NOT NULL DEFAULT 'stopped', -- 'stopped', 'running', 'error', 'pending_stop'
    config JSONB NOT NULL,                 -- параметры стратегии (JSON)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_run_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,
    metadata JSONB,                        -- дополнительные данные
    
    CONSTRAINT valid_status CHECK (status IN ('stopped', 'running', 'error', 'pending_stop'))
);

-- Индексы для быстрого поиска
CREATE UNIQUE INDEX idx_robots_name ON robots(status);
CREATE INDEX idx_robots_status ON robots(status);
CREATE INDEX idx_robots_exchange ON robots(exchange);
CREATE INDEX idx_robots_strategy_type ON robots(strategy_type);

-- Комментарии к таблице
COMMENT ON TABLE robots IS 'Реестр зарегистрированных торговых роботов';
COMMENT ON COLUMN robots.id IS 'Уникальный идентификатор робота';
COMMENT ON COLUMN robots.name IS 'Человеко-читаемое имя робота';
COMMENT ON COLUMN robots.strategy_type IS 'Тип стратегии';
COMMENT ON COLUMN robots.symbol IS 'Торгуемый инструмент';
COMMENT ON COLUMN robots.exchange IS 'Биржа';
COMMENT ON COLUMN robots.status IS 'Текущий статус робота';
COMMENT ON COLUMN robots.config IS 'JSON конфигурация стратегии';
COMMENT ON COLUMN robots.metadata IS 'Дополнительные метаданные';
```

#### Robot

```golang
// internal/models/robot.go
package models

import (
    "time"
    "github.com/google/uuid"
)

type RobotStatus string

const (
    RobotStatusStopped     RobotStatus = "stopped"
    RobotStatusRunning     RobotStatus = "running"
    RobotStatusError       RobotStatus = "error"
    RobotStatusPendingStop RobotStatus = "pending_stop"
)

type Robot struct {
    ID           uuid.UUID          `db:"id" json:"id"`
    Name         string             `db:"name" json:"name"`
    StrategyType string             `db:"strategy_type" json:"strategy_type"`
    Symbol       string             `db:"symbol" json:"symbol"`
    Exchange     string             `db:"exchange" json:"exchange"`
    Status       RobotStatus        `db:"status" json:"status"`
    Config       map[string]any     `db:"config" json:"config"`
    CreatedAt    time.Time          `db:"created_at" json:"created_at"`
    UpdatedAt    time.Time          `db:"updated_at" json:"updated_at"`
    LastRunAt    *time.Time         `db:"last_run_at" json:"last_run_at,omitempty"`
    LastError    *string            `db:"last_error" json:"last_error,omitempty"`
    Metadata     map[string]any     `db:"metadata" json:"metadata,omitempty"`
}

// Валидация конфигурации
func (r *Robot) Validate() error {
    if r.Name == "" {
        return fmt.Errorf("robot name is required")
    }
    if r.StrategyType == "" {
        return fmt.Errorf("strategy type is required")
    }
    if r.Symbol == "" {
        return fmt.Errorf("symbol is required")
    }
    return nil
}
```
### Конфиг робота

```yaml
# robot_config.yaml
# Конфигурация торгового робота

# Основная информация о роботе
id: "123e4567-e89b-12d3-a456-426614174000"
name: "SiH6_Classic_1"
strategy_type: "futures_universal_classic"
symbol: "SiH6"
exchange: "finam"
status: "running"  # stopped, running, error, pending_stop

# Конфигурация стратегии
config:
  # Общие настройки робота
  max_positions: 1
  stop_loss_percent: 2.5
  take_profit_percent: 5.0
  trailing_stop: true
  position_size: 0.1
  
  # Индикаторы
  indicators:
    sma_short: 10
    sma_long: 30

  # Параметры стратегии FuturesUniversalClassic
  strategy_params:
    name: "FuturesUniversalClassic"
    description: "Futures trading system based on SMA crossovers"
    
    # Идентификатор для идемпотентности
    idempotencyKey:
      - version
      - date_from
      - date_to
      - label
      - instrument_type
      - start_capital
      - absolute_commission
      - allocation_per_position
      - start_window_time
      - end_window_time
      - open_deal_time
      - close_deal_time
      - long_threshold
      - short_threshold
      - close_before_weekend
      - take_profit
      - stop_loss

    # Идентификация стратегии
    label: "cny-classic-robot"
    version: 1
    instrument_type: "CNY"
    
    # Капитал и комиссии
    start_capital: 100000
    absolute_commission: 0.45  # 0.45 RUB per contract
    allocation_per_position: 1  # 0.5 = 50%, 2 = 200% allocation per position
    
    # Временной период
    date_from: "2025-11-01T00:00:00Z"
    date_to: "2026-08-01T00:00:00Z"
    
    # Окна времени (в минутах с начала торговой сессии)
    start_window_time: 581   # 09:41
    end_window_time: 583     # 09:43
    open_deal_time: 584      # 09:44
    close_deal_time: 586     # 09:46
    
    # Пороги для сигналов
    long_threshold: 0        # 0.4% для длинной позиции
    short_threshold: 0       # 0.2% для короткой позиции
    
    # Управление позициями
    close_before_weekend: true
    take_profit: null        # если null, используется значение из config.take_profit_percent
    stop_loss: null          # если null, используется значение из config.stop_loss_percent

# Метаданные
metadata:
  version: "1.2.0"
  description: "Main trading bot for Si futures"
  created_by: "trading_team"
  environment: "production"

# Логирование
logging:
  level: "info"  # debug, info, warn, error
  file_path: "/var/log/trading_robot/{{.robot_name}}/app.log"
  max_size: 100  # MB
  max_backups: 30
  max_age: 30    # days
  compress: true
  json_format: true

# Подключение к бирже
exchange_config:
  name: "finam"
  api_url: "https://trade.finam.ru"
  ws_url: "wss://trade.finam.ru/ws"
  timeout_seconds: 30
  retry_attempts: 3
  retry_delay_seconds: 5
```

### robot_runs

```sql
-- История запусков роботов
CREATE TABLE robot_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    started_at TIMESTAMP NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMP,
    status TEXT NOT NULL, 
    exit_reason TEXT,     
    initial_balance DECIMAL(20, 8),
    final_balance DECIMAL(20, 8),
    pnl DECIMAL(20, 8),   
    error_message TEXT,
    metadata JSONB,
    
    CONSTRAINT valid_run_status CHECK (status IN ('started', 'running', 'stopped', 'crashed', 'completed'))
);

CREATE INDEX idx_robot_runs_robot_id ON robot_runs(robot_id);
CREATE INDEX idx_robot_runs_status ON robot_runs(status);
```

### strategy_snapshots

```sql
-- Снапшоты состояния стратегии
CREATE TABLE strategy_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES robot_runs(id),
    position_id UUID REFERENCES finam_positions(id),
    
    -- Состояние стратегии
    state_data JSONB NOT NULL,  
    indicators_data JSONB,      
    
    -- Метаданные снапшота
    snapshot_type TEXT NOT NULL DEFAULT 'periodic',
    is_active BOOLEAN DEFAULT TRUE,
    restored_at TIMESTAMP,
    checksum TEXT,             -- CRC32 для проверки целостности
    
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_snapshot_type CHECK (snapshot_type IN ('periodic', 'on_position_open', 'on_position_close', 'on_start', 'manual'))
);

CREATE INDEX idx_strategy_snapshots_robot_id ON strategy_snapshots(robot_id);
CREATE INDEX idx_strategy_snapshots_is_active ON strategy_snapshots(is_active);

```

### Stores

```golang
type RobotRepository interface {
    Create(ctx context.Context, robot *models.Robot) error
    GetByID(ctx context.Context, id uuid.UUID) (*models.Robot, error)
    GetBySymbol(ctx context.Context, symbol string) ([]*models.Robot, error)
    Update(ctx context.Context, robot *models.Robot) error
    UpdateStatus(ctx context.Context, id uuid.UUID, status models.RobotStatus, errMsg *string) error
    List(ctx context.Context, filter RobotFilter) ([]*models.Robot, error)
    Delete(ctx context.Context, id uuid.UUID) error
}
```

```golang

```

### RecoveryManager

```golang
// internal/trading_system/engine/recovery_manager.go
package engine

import (
    "context"
    "github.com/google/uuid"
)

// RecoveryManager отвечает за восстановление состояния робота после сбоев
type RecoveryManager interface {
    // RecoverRobot выполняет полное восстановление робота при запуске
    // Восстанавливает: позиции, состояние стратегии, контекст выполнения
    RecoverRobot(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // RecoverPositions восстанавливает только позиции (сверка с биржей)
    RecoverPositions(ctx context.Context, robotID uuid.UUID) error
    
    // RecoverStrategyState восстанавливает состояние стратегии из снапшота
    RecoverStrategyState(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // SyncPositions синхронизирует локальные позиции с биржевыми
    SyncPositions(ctx context.Context, robotID uuid.UUID) error
    
    // GetRecoveryStatus возвращает статус восстановления
    GetRecoveryStatus(ctx context.Context, robotID uuid.UUID) (*RecoveryStatus, error)
}

// RecoveryStatus содержит информацию о процессе восстановления
type RecoveryStatus struct {
    RobotID          uuid.UUID `json:"robot_id"`
    IsRecovered      bool      `json:"is_recovered"`
    RecoveredAt      *int64    `json:"recovered_at,omitempty"`
    LastSnapshotID   *uuid.UUID `json:"last_snapshot_id,omitempty"`
    OpenPositions    int       `json:"open_positions"`
    SyncStatus       string    `json:"sync_status"` // pending, synced, error
    ErrorMessage     string    `json:"error_message,omitempty"`
    RecoveryAttempts int       `json:"recovery_attempts"`
}
```

### FinamOrder

```sql
-- Миграция для finam_orders
CREATE TABLE finam_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES robot_runs(id),
    position_id UUID REFERENCES finam_positions(id),
    
    -- Данные ордера
    account_id TEXT NOT NULL,
    symbol TEXT NOT NULL,
    quantity DECIMAL(20, 8) NOT NULL,
    side TEXT NOT NULL,
    order_type TEXT NOT NULL,
    time_in_force TEXT,
    limit_price DECIMAL(20, 8),
    stop_price DECIMAL(20, 8),
    stop_condition TEXT,
    client_order_id TEXT,
    valid_before TEXT,
    comment TEXT,
    
    -- Данные исполнения
    order_id TEXT,
    exec_id TEXT,
    status TEXT NOT NULL,
    filled_quantity DECIMAL(20, 8) DEFAULT 0,
    avg_price DECIMAL(20, 8),
    
    -- Временные метки
    transact_at TIMESTAMP,
    accept_at TIMESTAMP,
    withdraw_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Прочие данные
    legs JSONB,
    sltp_order JSONB,
    triggered_order_id TEXT,
    metadata JSONB,
    
    CONSTRAINT valid_side CHECK (side IN ('BUY', 'SELL', 'UNKNOWN')),
    CONSTRAINT valid_order_type CHECK (order_type IN ('ORDER_TYPE_UNSPECIFIED', 'ORDER_TYPE_MARKET', 'ORDER_TYPE_LIMIT', 'ORDER_TYPE_STOP', 'ORDER_TYPE_STOP_LIMIT'))
);

CREATE INDEX idx_finam_orders_robot_id ON finam_orders(robot_id);
CREATE INDEX idx_finam_orders_order_id ON finam_orders(order_id);
CREATE INDEX idx_finam_orders_status ON finam_orders(status);
CREATE INDEX idx_finam_orders_created_at ON finam_orders(created_at);
```

###

```sql
// internal/trading_system/engine/recovery_manager.go
package engine

import (
    "context"
    "github.com/google/uuid"
)

// RecoveryManager отвечает за восстановление состояния робота после сбоев
type RecoveryManager interface {
    // RecoverRobot выполняет полное восстановление робота при запуске
    // Восстанавливает: позиции, состояние стратегии, контекст выполнения
    RecoverRobot(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // RecoverPositions восстанавливает только позиции (сверка с биржей)
    RecoverPositions(ctx context.Context, robotID uuid.UUID) error
    
    // RecoverStrategyState восстанавливает состояние стратегии из снапшота
    RecoverStrategyState(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // SyncPositions синхронизирует локальные позиции с биржевыми
    SyncPositions(ctx context.Context, robotID uuid.UUID) error
    
    // GetRecoveryStatus возвращает статус восстановления
    GetRecoveryStatus(ctx context.Context, robotID uuid.UUID) (*RecoveryStatus, error)
}

// RecoveryStatus содержит информацию о процессе восстановления
type RecoveryStatus struct {
    RobotID          uuid.UUID `json:"robot_id"`
    IsRecovered      bool      `json:"is_recovered"`
    RecoveredAt      *int64    `json:"recovered_at,omitempty"`
    LastSnapshotID   *uuid.UUID `json:"last_snapshot_id,omitempty"`
    OpenPositions    int       `json:"open_positions"`
    SyncStatus       string    `json:"sync_status"` // pending, synced, error
    ErrorMessage     string    `json:"error_message,omitempty"`
    RecoveryAttempts int       `json:"recovery_attempts"`
}

// ExchangePosition представляет позицию на бирже
type ExchangePosition struct {
    ID              string  `json:"id"`
    Symbol          string  `json:"symbol"`
    Direction       string  `json:"direction"` // long/short
    Volume          float64 `json:"volume"`
    EntryPrice      float64 `json:"entry_price"`
    CurrentPrice    float64 `json:"current_price"`
    UnrealizedPnL   float64 `json:"unrealized_pnl"`
    Leverage        int     `json:"leverage"`
    LiquidationPrice float64 `json:"liquidation_price"`
    OpenedAt        int64   `json:"opened_at"`
}

Расширенная версия с дополнительными методами
go

// internal/trading_system/engine/recovery_manager.go
package engine

import (
    "context"
    "time"
    "github.com/google/uuid"
)

// RecoveryManager отвечает за восстановление состояния робота после сбоев
type RecoveryManager interface {
    // ===== Основные методы восстановления =====
    
    // RecoverRobot выполняет полное восстановление робота при запуске
    // Включает: позиции, состояние стратегии, индикаторы, контекст выполнения
    RecoverRobot(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // RecoverPositions восстанавливает только позиции (сверка с биржей)
    RecoverPositions(ctx context.Context, robotID uuid.UUID) error
    
    // RecoverStrategyState восстанавливает состояние стратегии из снапшота
    RecoverStrategyState(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // ===== Методы синхронизации =====
    
    // SyncPositions синхронизирует локальные позиции с биржевыми
    // Приоритет у биржи - локальные позиции обновляются согласно биржевым данным
    SyncPositions(ctx context.Context, robotID uuid.UUID) error
    
    // SyncOrders синхронизирует локальные ордера с биржевыми
    SyncOrders(ctx context.Context, robotID uuid.UUID) error
    
    // ValidateState проверяет валидность состояния стратегии
    ValidateState(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy) error
    
    // ===== Методы для работы со снапшотами =====
    
    // SaveSnapshot сохраняет текущее состояние стратегии
    SaveSnapshot(ctx context.Context, robotID uuid.UUID, strategy PersistableStrategy, snapshotType string) error
    
    // LoadSnapshot загружает последний снапшот
    LoadSnapshot(ctx context.Context, robotID uuid.UUID) (*StrategySnapshot, error)
    
    // GetLastSnapshot возвращает последний снапшот без восстановления
    GetLastSnapshot(ctx context.Context, robotID uuid.UUID) (*StrategySnapshot, error)
    
    // ListSnapshots возвращает список всех снапшотов для робота
    ListSnapshots(ctx context.Context, robotID uuid.UUID, limit int) ([]*StrategySnapshot, error)
    
    // DeleteSnapshot удаляет снапшот
    DeleteSnapshot(ctx context.Context, snapshotID uuid.UUID) error
    
    // ===== Методы состояния и статуса =====
    
    // GetRecoveryStatus возвращает статус восстановления
    GetRecoveryStatus(ctx context.Context, robotID uuid.UUID) (*RecoveryStatus, error)
    
    // IsRecovered проверяет, был ли робот восстановлен
    IsRecovered(ctx context.Context, robotID uuid.UUID) (bool, error)
    
    // GetRecoveryHistory возвращает историю восстановлений
    GetRecoveryHistory(ctx context.Context, robotID uuid.UUID, limit int) ([]*RecoveryHistory, error)
    
    // ===== Дополнительные методы =====
    
    // SetRecoveryTimeout устанавливает таймаут на восстановление
    SetRecoveryTimeout(timeout time.Duration)
    
    // SetMaxAttempts устанавливает максимальное количество попыток
    SetMaxAttempts(attempts int)
    
    // SetFallbackStrategy устанавливает стратегию на случай неудачного восстановления
    SetFallbackStrategy(fallback func(ctx context.Context, robotID uuid.UUID) error)
    
    // ClearRecoveryState очищает состояние восстановления для робота
    ClearRecoveryState(ctx context.Context, robotID uuid.UUID) error
}

// ===== Структуры данных =====

// RecoveryStatus содержит информацию о процессе восстановления
type RecoveryStatus struct {
    RobotID          uuid.UUID  `json:"robot_id"`
    IsRecovered      bool       `json:"is_recovered"`
    RecoveredAt      *time.Time `json:"recovered_at,omitempty"`
    LastSnapshotID   *uuid.UUID `json:"last_snapshot_id,omitempty"`
    OpenPositions    int        `json:"open_positions"`
    SyncStatus       string     `json:"sync_status"` // pending, synced, error, partial
    ErrorMessage     string     `json:"error_message,omitempty"`
    RecoveryAttempts int        `json:"recovery_attempts"`
    LastAttemptAt    *time.Time `json:"last_attempt_at,omitempty"`
    StrategyState    string     `json:"strategy_state"` // loaded, empty, error
    HasOpenPosition  bool       `json:"has_open_position"`
}

// RecoveryHistory запись истории восстановления
type RecoveryHistory struct {
    ID            uuid.UUID  `json:"id"`
    RobotID       uuid.UUID  `json:"robot_id"`
    AttemptedAt   time.Time  `json:"attempted_at"`
    Duration      int64      `json:"duration_ms"`
    Success       bool       `json:"success"`
    ErrorMessage  string     `json:"error_message,omitempty"`
    SnapshotID    *uuid.UUID `json:"snapshot_id,omitempty"`
    RestoredFrom  string     `json:"restored_from"` // snapshot, exchange, clean
}

// StrategySnapshot представляет снапшот состояния стратегии
type StrategySnapshot struct {
    ID            uuid.UUID       `json:"id"`
    RobotID       uuid.UUID       `json:"robot_id"`
    RunID         *uuid.UUID      `json:"run_id,omitempty"`
    PositionID    *uuid.UUID      `json:"position_id,omitempty"`
    StateData     []byte          `json:"state_data"`
    IndicatorsData map[string]any `json:"indicators_data,omitempty"`
    SnapshotType  string          `json:"snapshot_type"` // periodic, on_position_open, on_position_close, on_start, manual
    IsActive      bool            `json:"is_active"`
    RestoredAt    *time.Time      `json:"restored_at,omitempty"`
    Checksum      string          `json:"checksum"`
    Version       string          `json:"version"`
    CreatedAt     time.Time       `json:"created_at"`
}

// ===== ExchangePosition (дополненная версия) =====

// ExchangePosition представляет позицию на бирже
type ExchangePosition struct {
    ID               string  `json:"id"`
    Symbol           string  `json:"symbol"`
    Direction        string  `json:"direction"` // long/short
    Volume           float64 `json:"volume"`
    EntryPrice       float64 `json:"entry_price"`
    CurrentPrice     float64 `json:"current_price"`
    UnrealizedPnL    float64 `json:"unrealized_pnl"`
    Leverage         int     `json:"leverage"`
    LiquidationPrice float64 `json:"liquidation_price"`
    Margin           float64 `json:"margin"`
    OpenedAt         int64   `json:"opened_at"`
    UpdatedAt        int64   `json:"updated_at"`
}

// ===== Интерфейс ExchangeClient для RecoveryManager =====

// ExchangeClient определяет методы для работы с биржей
type ExchangeClient interface {
    // Получение данных
    GetPositions(ctx context.Context, robotID uuid.UUID) ([]ExchangePosition, error)
    GetOrders(ctx context.Context, robotID uuid.UUID) ([]ExchangeOrder, error)
    GetAccountBalance(ctx context.Context) (float64, error)
    
    // Проверка соединения
    HealthCheck(ctx context.Context) error
    IsConnected() bool
    
    // Синхронизация
    SyncPosition(ctx context.Context, positionID string) (*ExchangePosition, error)
    CancelOrder(ctx context.Context, orderID string) error
}

// ExchangeOrder представляет ордер на бирже
type ExchangeOrder struct {
    ID            string  `json:"id"`
    Symbol        string  `json:"symbol"`
    Side          string  `json:"side"` // buy/sell
    Type          string  `json:"type"` // market/limit/stop/stop_limit
    Quantity      float64 `json:"quantity"`
    Price         float64 `json:"price"`
    FilledQty     float64 `json:"filled_qty"`
    AvgPrice      float64 `json:"avg_price"`
    Status        string  `json:"status"` // new/partial/filled/canceled/rejected
    CreatedAt     int64   `json:"created_at"`
    UpdatedAt     int64   `json:"updated_at"`
}

Пример реализации RecoveryManager
go

// internal/trading_system/engine/recovery_manager_impl.go
package engine

import (
    "context"
    "fmt"
    "sync"
    "time"
    "github.com/google/uuid"
    "your-project/internal/logger"
    "your-project/internal/models"
    "your-project/internal/storage/repositories"
)

type recoveryManager struct {
    mu sync.RWMutex
    
    // Репозитории
    robotRepo    repositories.RobotRepository
    positionRepo repositories.PositionRepository
    snapshotRepo repositories.StrategySnapshotRepository
    runRepo      repositories.RobotRunRepository
    
    // Клиенты
    exchangeClient ExchangeClient
    logger         *logger.Logger
    
    // Настройки
    timeout       time.Duration
    maxAttempts   int
    fallbackFn    func(ctx context.Context, robotID uuid.UUID) error
    
    // Кеш статусов
    statusCache map[uuid.UUID]*RecoveryStatus
}

func NewRecoveryManager(
    robotRepo repositories.RobotRepository,
    positionRepo repositories.PositionRepository,
    snapshotRepo repositories.StrategySnapshotRepository,
    runRepo repositories.RobotRunRepository,
    exchangeClient ExchangeClient,
    logger *logger.Logger,
) RecoveryManager {
    return &recoveryManager{
        robotRepo:     robotRepo,
        positionRepo:  positionRepo,
        snapshotRepo:  snapshotRepo,
        runRepo:       runRepo,
        exchangeClient: exchangeClient,
        logger:        logger,
        timeout:       30 * time.Second,
        maxAttempts:   3,
        statusCache:   make(map[uuid.UUID]*RecoveryStatus),
    }
}

// RecoverRobot выполняет полное восстановление
func (rm *recoveryManager) RecoverRobot(
    ctx context.Context,
    robotID uuid.UUID,
    strategy PersistableStrategy,
) error {
    rm.mu.Lock()
    defer rm.mu.Unlock()
    
    // Логируем начало восстановления
    rm.logger.Info().
        Str("robot_id", robotID.String()).
        Msg("Starting robot recovery")
    
    // Проверяем соединение с биржей
    if err := rm.exchangeClient.HealthCheck(ctx); err != nil {
        return fmt.Errorf("exchange not available: %w", err)
    }
    
    // 1. Восстанавливаем позиции
    if err := rm.syncPositions(ctx, robotID); err != nil {
        rm.logger.Error().
            Err(err).
            Str("robot_id", robotID.String()).
            Msg("Failed to sync positions")
        return fmt.Errorf("failed to sync positions: %w", err)
    }
    
    // 2. Восстанавливаем состояние стратегии
    if err := rm.recoverStrategyState(ctx, robotID, strategy); err != nil {
        // Если нет снапшота - начинаем с чистого состояния
        if err == ErrNoSnapshot {
            rm.logger.Info().
                Str("robot_id", robotID.String()).
                Msg("No snapshot found, starting with clean state")
            return nil
        }
        return fmt.Errorf("failed to recover strategy state: %w", err)
    }
    
    // 3. Обновляем статус робота
    if err := rm.robotRepo.UpdateStatus(ctx, robotID, models.RobotStatusRunning, nil); err != nil {
        rm.logger.Error().
            Err(err).
            Str("robot_id", robotID.String()).
            Msg("Failed to update robot status")
    }
    
    rm.logger.Info().
        Str("robot_id", robotID.String()).
        Msg("Robot recovery completed successfully")
    
    return nil
}

// recoverStrategyState восстанавливает состояние стратегии
func (rm *recoveryManager) recoverStrategyState(
    ctx context.Context,
    robotID uuid.UUID,
    strategy PersistableStrategy,
) error {
    // Получаем последний активный снапшот
    snapshot, err := rm.snapshotRepo.GetLastActive(ctx, robotID)
    if err != nil {
        return ErrNoSnapshot
    }
    
    // Проверяем целостность
    if err := strategy.ValidateState(snapshot.StateData); err != nil {
        return fmt.Errorf("invalid snapshot data: %w", err)
    }
    
    // Загружаем состояние
    if err := strategy.LoadState(snapshot.StateData); err != nil {
        return fmt.Errorf("failed to load state: %w", err)
    }
    
    // Отмечаем снапшот как восстановленный
    if err := rm.snapshotRepo.MarkRestored(ctx, snapshot.ID); err != nil {
        // Логируем ошибку, но не прерываем
        rm.logger.Warn().
            Err(err).
            Str("snapshot_id", snapshot.ID.String()).
            Msg("Failed to mark snapshot as restored")
    }
    
    return nil
}

Использование RecoveryManager в Engine
go

// internal/trading_system/engine/engine.go
package engine

func (e *Engine) Start(ctx context.Context) error {
    // Создаем RecoveryManager
    recoveryMgr := NewRecoveryManager(
        e.robotRepo,
        e.positionRepo,
        e.snapshotRepo,
        e.runRepo,
        e.exchangeClient,
        e.logger,
    )
    
    // Выполняем восстановление
    if err := recoveryMgr.RecoverRobot(ctx, e.robotID, e.strategy); err != nil {
        return fmt.Errorf("failed to recover robot: %w", err)
    }
    
    // Проверяем статус восстановления
    status, err := recoveryMgr.GetRecoveryStatus(ctx, e.robotID)
    if err != nil {
        e.logger.Warn().
            Err(err).
            Msg("Failed to get recovery status")
    } else {
        e.logger.Info().
            Bool("is_recovered", status.IsRecovered).
            Int("open_positions", status.OpenPositions).
            Msg("Recovery status")
    }
    
    // Запускаем основной цикл
    return e.mainLoop(ctx)
}

уточним:

эти структуры определены в прото файлах клиента финам и поставляются как зависимость. Нужно сделать обертку, чтобы класть их в БД
FinamOrder - это:

type Order struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// Идентификатор аккаунта
	AccountId string `protobuf:"bytes,1,opt,name=account_id,json=accountId,proto3" json:"account_id,omitempty"`
	// Символ инструмента
	Symbol string `protobuf:"bytes,2,opt,name=symbol,proto3" json:"symbol,omitempty"`
	// Количество в шт.
	Quantity *decimal.Decimal `protobuf:"bytes,3,opt,name=quantity,proto3" json:"quantity,omitempty"`
	// Сторона (long или short)
	Side v1.Side `protobuf:"varint,4,opt,name=side,proto3,enum=grpc.tradeapi.v1.Side" json:"side,omitempty"`
	// Тип заявки
	Type OrderType `protobuf:"varint,5,opt,name=type,proto3,enum=grpc.tradeapi.v1.orders.OrderType" json:"type,omitempty"`
	// Срок действия заявки
	TimeInForce TimeInForce `protobuf:"varint,6,opt,name=time_in_force,json=timeInForce,proto3,enum=grpc.tradeapi.v1.orders.TimeInForce" json:"time_in_force,omitempty"`
	// Необходимо для лимитной и стоп лимитной заявки
	LimitPrice *decimal.Decimal `protobuf:"bytes,7,opt,name=limit_price,json=limitPrice,proto3" json:"limit_price,omitempty"`
	// Необходимо для стоп рыночной и стоп лимитной заявки
	StopPrice *decimal.Decimal `protobuf:"bytes,8,opt,name=stop_price,json=stopPrice,proto3" json:"stop_price,omitempty"`
	// Необходимо для стоп рыночной и стоп лимитной заявки
	StopCondition StopCondition `protobuf:"varint,9,opt,name=stop_condition,json=stopCondition,proto3,enum=grpc.tradeapi.v1.orders.StopCondition" json:"stop_condition,omitempty"`
	// Необходимо для мульти лег заявки
	Legs []*Leg `protobuf:"bytes,10,rep,name=legs,proto3" json:"legs,omitempty"`
	// Уникальный идентификатор заявки. Автоматически генерируется, если не отправлен. (максимум 20 символов)
	ClientOrderId string `protobuf:"bytes,11,opt,name=client_order_id,json=clientOrderId,proto3" json:"client_order_id,omitempty"`
	// Срок действия условной заявки. Заполняется для заявок с типом ORDER_TYPE_STOP, ORDER_TYPE_STOP_LIMIT
	ValidBefore ValidBefore `protobuf:"varint,12,opt,name=valid_before,json=validBefore,proto3,enum=grpc.tradeapi.v1.orders.ValidBefore" json:"valid_before,omitempty"`
	// Метка заявки. (максимум 128 символов)
	Comment       string `protobuf:"bytes,13,opt,name=comment,proto3" json:"comment,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

FinamState.- это OrderState

// Состояние заявки
type OrderState struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// Идентификатор заявки
	OrderId string `protobuf:"bytes,1,opt,name=order_id,json=orderId,proto3" json:"order_id,omitempty"`
	// Идентификатор исполнения
	ExecId string `protobuf:"bytes,2,opt,name=exec_id,json=execId,proto3" json:"exec_id,omitempty"`
	// Статус заявки
	Status OrderStatus `protobuf:"varint,3,opt,name=status,proto3,enum=grpc.tradeapi.v1.orders.OrderStatus" json:"status,omitempty"`
	// Заявка
	Order *Order `protobuf:"bytes,4,opt,name=order,proto3" json:"order,omitempty"`
	// Дата и время выставления заявки
	TransactAt *timestamppb.Timestamp `protobuf:"bytes,5,opt,name=transact_at,json=transactAt,proto3" json:"transact_at,omitempty"`
	// Дата и время принятия заявки
	AcceptAt *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=accept_at,json=acceptAt,proto3" json:"accept_at,omitempty"`
	// Дата и время  отмены заявки
	WithdrawAt *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=withdraw_at,json=withdrawAt,proto3" json:"withdraw_at,omitempty"`
	// Начальный объем (заполняется только для биржевой заявки)
	InitialQuantity *decimal.Decimal `protobuf:"bytes,8,opt,name=initial_quantity,json=initialQuantity,proto3" json:"initial_quantity,omitempty"`
	// Исполненный объем (заполняется только для биржевой заявки)
	ExecutedQuantity *decimal.Decimal `protobuf:"bytes,9,opt,name=executed_quantity,json=executedQuantity,proto3" json:"executed_quantity,omitempty"`
	// Оставшийся объем (заполняется только для биржевой заявки)
	RemainingQuantity *decimal.Decimal `protobuf:"bytes,10,opt,name=remaining_quantity,json=remainingQuantity,proto3" json:"remaining_quantity,omitempty"`
	// Информация о SL/TP заявке
	SltpOrder *SLTPOrder `protobuf:"bytes,11,opt,name=sltp_order,json=sltpOrder,proto3" json:"sltp_order,omitempty"`
	// Идентификатор биржевой заявки, порожденной в результате срабатывания условия или достижения стоп-цены.
	TriggeredOrderId string `protobuf:"bytes,12,opt,name=triggered_order_id,json=triggeredOrderId,proto3" json:"triggered_order_id,omitempty"`
	unknownFields    protoimpl.UnknownFields
	sizeCache        protoimpl.SizeCache
}

Отлично! Теперь понятно. Нужно сделать обертку для хранения Finam структур в БД. Вот решение:
go

// internal/models/finam_wrappers.go
package models

import (
    "database/sql/driver"
    "encoding/json"
    "fmt"
    "time"
    
    "github.com/google/uuid"
    "github.com/shopspring/decimal"
    "google.golang.org/protobuf/types/known/timestamppb"
    
    finam "grpc.tradeapi.v1" // импорт proto файлов
    finamOrders "grpc.tradeapi.v1.orders"
)

// ===== FinamOrderWrapper - обертка для хранения Order в БД =====

// FinamOrderWrapper представляет Order для хранения в БД
type FinamOrderWrapper struct {
    // Основные поля
    AccountId     string          `db:"account_id" json:"account_id"`
    Symbol        string          `db:"symbol" json:"symbol"`
    Quantity      decimal.Decimal `db:"quantity" json:"quantity"`
    Side          string          `db:"side" json:"side"`           // long/short
    OrderType     string          `db:"order_type" json:"order_type"` // market/limit/stop/stop_limit
    TimeInForce   string          `db:"time_in_force" json:"time_in_force"`
    LimitPrice    decimal.Decimal `db:"limit_price" json:"limit_price"`
    StopPrice     decimal.Decimal `db:"stop_price" json:"stop_price"`
    StopCondition string          `db:"stop_condition" json:"stop_condition"`
    ClientOrderId string          `db:"client_order_id" json:"client_order_id"`
    ValidBefore   string          `db:"valid_before" json:"valid_before"`
    Comment       string          `db:"comment" json:"comment"`
    
    // Дополнительные поля для хранения в БД
    ID            uuid.UUID       `db:"id" json:"id"`
    RobotID       uuid.UUID       `db:"robot_id" json:"robot_id"`
    RunID         *uuid.UUID      `db:"run_id" json:"run_id,omitempty"`
    PositionID    *uuid.UUID      `db:"position_id" json:"position_id,omitempty"`
    
    // Данные об исполнении
    OrderId       string          `db:"order_id" json:"order_id"`
    ExecId        string          `db:"exec_id" json:"exec_id"`
    Status        string          `db:"status" json:"status"`
    FilledQuantity decimal.Decimal `db:"filled_quantity" json:"filled_quantity"`
    AvgPrice      decimal.Decimal `db:"avg_price" json:"avg_price"`
    
    // Временные метки
    TransactAt    *time.Time      `db:"transact_at" json:"transact_at,omitempty"`
    AcceptAt      *time.Time      `db:"accept_at" json:"accept_at,omitempty"`
    WithdrawAt    *time.Time      `db:"withdraw_at" json:"withdraw_at,omitempty"`
    CreatedAt     time.Time       `db:"created_at" json:"created_at"`
    UpdatedAt     time.Time       `db:"updated_at" json:"updated_at"`
    
    // Прочие данные
    Legs          []byte          `db:"legs" json:"legs,omitempty"`         // JSON сериализованные Legs
    SLTPOrder     []byte          `db:"sltp_order" json:"sltp_order,omitempty"` // JSON сериализованный SLTPOrder
    TriggeredOrderId string       `db:"triggered_order_id" json:"triggered_order_id,omitempty"`
    Metadata      map[string]any  `db:"metadata" json:"metadata,omitempty"`
}

// TableName возвращает имя таблицы
func (FinamOrderWrapper) TableName() string {
    return "finam_orders"
}

// ===== FinamOrderStateWrapper - обертка для хранения OrderState в БД =====

// FinamOrderStateWrapper представляет OrderState для хранения в БД
type FinamOrderStateWrapper struct {
    // Основные поля из OrderState
    OrderId          string          `db:"order_id" json:"order_id"`
    ExecId           string          `db:"exec_id" json:"exec_id"`
    Status           string          `db:"status" json:"status"`
    TransactAt       *time.Time      `db:"transact_at" json:"transact_at,omitempty"`
    AcceptAt         *time.Time      `db:"accept_at" json:"accept_at,omitempty"`
    WithdrawAt       *time.Time      `db:"withdraw_at" json:"withdraw_at,omitempty"`
    InitialQuantity  decimal.Decimal `db:"initial_quantity" json:"initial_quantity"`
    ExecutedQuantity decimal.Decimal `db:"executed_quantity" json:"executed_quantity"`
    RemainingQuantity decimal.Decimal `db:"remaining_quantity" json:"remaining_quantity"`
    TriggeredOrderId string          `db:"triggered_order_id" json:"triggered_order_id,omitempty"`
    
    // Ссылки на другие таблицы
    ID               uuid.UUID       `db:"id" json:"id"`
    RobotID          uuid.UUID       `db:"robot_id" json:"robot_id"`
    RunID            *uuid.UUID      `db:"run_id" json:"run_id,omitempty"`
    PositionID       *uuid.UUID      `db:"position_id" json:"position_id,omitempty"`
    
    // Связанный ордер (хранится как JSONB)
    OrderData        []byte          `db:"order_data" json:"order_data,omitempty"` // JSON сериализованный Order
    
    // SLTP информация
    SLTPOrderData    []byte          `db:"sltp_order_data" json:"sltp_order_data,omitempty"`
    
    // Временные метки
    CreatedAt        time.Time       `db:"created_at" json:"created_at"`
    UpdatedAt        time.Time       `db:"updated_at" json:"updated_at"`
}

// TableName возвращает имя таблицы
func (FinamOrderStateWrapper) TableName() string {
    return "finam_order_states"
}

// ===== Конвертеры для FinamOrder =====

// FromFinamOrder конвертирует Finam Order в FinamOrderWrapper
func FromFinamOrder(order *finamOrders.Order, robotID uuid.UUID, runID, positionID *uuid.UUID) *FinamOrderWrapper {
    wrapper := &FinamOrderWrapper{
        ID:             uuid.New(),
        RobotID:        robotID,
        RunID:          runID,
        PositionID:     positionID,
        AccountId:      order.GetAccountId(),
        Symbol:         order.GetSymbol(),
        Side:           order.GetSide().String(),
        OrderType:      order.GetType().String(),
        TimeInForce:    order.GetTimeInForce().String(),
        ClientOrderId:  order.GetClientOrderId(),
        ValidBefore:    order.GetValidBefore().String(),
        Comment:        order.GetComment(),
        Status:         "new",
        CreatedAt:      time.Now(),
        UpdatedAt:      time.Now(),
        Metadata:       make(map[string]any),
    }
    
    // Количество
    if q := order.GetQuantity(); q != nil {
        wrapper.Quantity = *q
    }
    
    // Цены
    if lp := order.GetLimitPrice(); lp != nil {
        wrapper.LimitPrice = *lp
    }
    if sp := order.GetStopPrice(); sp != nil {
        wrapper.StopPrice = *sp
    }
    
    // StopCondition
    if sc := order.GetStopCondition(); sc != 0 {
        wrapper.StopCondition = sc.String()
    }
    
    // Legs - сериализуем в JSON
    if legs := order.GetLegs(); len(legs) > 0 {
        if data, err := json.Marshal(legs); err == nil {
            wrapper.Legs = data
        }
    }
    
    return wrapper
}

// ToFinamOrder конвертирует FinamOrderWrapper обратно в Finam Order
func (w *FinamOrderWrapper) ToFinamOrder() (*finamOrders.Order, error) {
    order := &finamOrders.Order{
        AccountId:      w.AccountId,
        Symbol:         w.Symbol,
        ClientOrderId:  w.ClientOrderId,
        Comment:        w.Comment,
    }
    
    // Количество
    if !w.Quantity.IsZero() {
        order.Quantity = &w.Quantity
    }
    
    // Сторона
    if side, ok := finamOrders.Side_value[w.Side]; ok {
        order.Side = finamOrders.Side(side)
    }
    
    // Тип ордера
    if orderType, ok := finamOrders.OrderType_value[w.OrderType]; ok {
        order.Type = finamOrders.OrderType(orderType)
    }
    
    // TimeInForce
    if tif, ok := finamOrders.TimeInForce_value[w.TimeInForce]; ok {
        order.TimeInForce = finamOrders.TimeInForce(tif)
    }
    
    // Цены
    if !w.LimitPrice.IsZero() {
        order.LimitPrice = &w.LimitPrice
    }
    if !w.StopPrice.IsZero() {
        order.StopPrice = &w.StopPrice
    }
    
    // StopCondition
    if sc, ok := finamOrders.StopCondition_value[w.StopCondition]; ok && sc != 0 {
        order.StopCondition = finamOrders.StopCondition(sc)
    }
    
    // ValidBefore
    if vb, ok := finamOrders.ValidBefore_value[w.ValidBefore]; ok && vb != 0 {
        order.ValidBefore = finamOrders.ValidBefore(vb)
    }
    
    // Legs - десериализуем из JSON
    if len(w.Legs) > 0 {
        var legs []*finamOrders.Leg
        if err := json.Unmarshal(w.Legs, &legs); err == nil {
            order.Legs = legs
        }
    }
    
    return order, nil
}

// ===== Конвертеры для OrderState =====

// FromFinamOrderState конвертирует Finam OrderState в FinamOrderStateWrapper
func FromFinamOrderState(state *finamOrders.OrderState, robotID uuid.UUID, runID, positionID *uuid.UUID) *FinamOrderStateWrapper {
    wrapper := &FinamOrderStateWrapper{
        ID:               uuid.New(),
        RobotID:          robotID,
        RunID:            runID,
        PositionID:       positionID,
        OrderId:          state.GetOrderId(),
        ExecId:           state.GetExecId(),
        Status:           state.GetStatus().String(),
        TriggeredOrderId: state.GetTriggeredOrderId(),
        CreatedAt:        time.Now(),
        UpdatedAt:        time.Now(),
    }
    
    // Временные метки
    if t := state.GetTransactAt(); t != nil {
        ts := t.AsTime()
        wrapper.TransactAt = &ts
    }
    if t := state.GetAcceptAt(); t != nil {
        ts := t.AsTime()
        wrapper.AcceptAt = &ts
    }
    if t := state.GetWithdrawAt(); t != nil {
        ts := t.AsTime()
        wrapper.WithdrawAt = &ts
    }
    
    // Количества
    if iq := state.GetInitialQuantity(); iq != nil {
        wrapper.InitialQuantity = *iq
    }
    if eq := state.GetExecutedQuantity(); eq != nil {
        wrapper.ExecutedQuantity = *eq
    }
    if rq := state.GetRemainingQuantity(); rq != nil {
        wrapper.RemainingQuantity = *rq
    }
    
    // Order - сериализуем в JSON
    if order := state.GetOrder(); order != nil {
        if data, err := json.Marshal(order); err == nil {
            wrapper.OrderData = data
        }
    }
    
    // SLTPOrder - сериализуем в JSON
    if sltp := state.GetSltpOrder(); sltp != nil {
        if data, err := json.Marshal(sltp); err == nil {
            wrapper.SLTPOrderData = data
        }
    }
    
    return wrapper
}

// ToFinamOrderState конвертирует FinamOrderStateWrapper обратно в Finam OrderState
func (w *FinamOrderStateWrapper) ToFinamOrderState() (*finamOrders.OrderState, error) {
    state := &finamOrders.OrderState{
        OrderId:          w.OrderId,
        ExecId:           w.ExecId,
        TriggeredOrderId: w.TriggeredOrderId,
    }
    
    // Статус
    if status, ok := finamOrders.OrderStatus_value[w.Status]; ok {
        state.Status = finamOrders.OrderStatus(status)
    }
    
    // Временные метки
    if w.TransactAt != nil {
        state.TransactAt = timestamppb.New(*w.TransactAt)
    }
    if w.AcceptAt != nil {
        state.AcceptAt = timestamppb.New(*w.AcceptAt)
    }
    if w.WithdrawAt != nil {
        state.WithdrawAt = timestamppb.New(*w.WithdrawAt)
    }
    
    // Количества
    if !w.InitialQuantity.IsZero() {
        state.InitialQuantity = &w.InitialQuantity
    }
    if !w.ExecutedQuantity.IsZero() {
        state.ExecutedQuantity = &w.ExecutedQuantity
    }
    if !w.RemainingQuantity.IsZero() {
        state.RemainingQuantity = &w.RemainingQuantity
    }
    
    // Order - десериализуем из JSON
    if len(w.OrderData) > 0 {
        var order finamOrders.Order
        if err := json.Unmarshal(w.OrderData, &order); err == nil {
            state.Order = &order
        }
    }
    
    // SLTPOrder - десериализуем из JSON
    if len(w.SLTPOrderData) > 0 {
        var sltp finamOrders.SLTPOrder
        if err := json.Unmarshal(w.SLTPOrderData, &sltp); err == nil {
            state.SltpOrder = &sltp
        }
    }
    
    return state, nil
}

// ===== SQL интерфейсы для работы с decimal.Decimal в БД =====

// Value реализует driver.Valuer для decimal.Decimal
func (d *CustomDecimal) Value() (driver.Value, error) {
    if d == nil {
        return nil, nil
    }
    return d.Decimal.String(), nil
}

// Scan реализует sql.Scanner для decimal.Decimal
func (d *CustomDecimal) Scan(value interface{}) error {
    if value == nil {
        return nil
    }
    
    var s string
    switch v := value.(type) {
    case string:
        s = v
    case []byte:
        s = string(v)
    default:
        return fmt.Errorf("cannot scan %T into CustomDecimal", value)
    }
    
    dec, err := decimal.NewFromString(s)
    if err != nil {
        return err
    }
    d.Decimal = dec
    return nil
}

// CustomDecimal обертка для decimal.Decimal с поддержкой SQL
type CustomDecimal struct {
    decimal.Decimal
}

// ===== SQL миграции для таблиц =====

/*
-- Миграция для finam_orders
CREATE TABLE finam_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES robot_runs(id),
    position_id UUID REFERENCES finam_positions(id),
    
    -- Данные ордера
    account_id TEXT NOT NULL,
    symbol TEXT NOT NULL,
    quantity DECIMAL(20, 8) NOT NULL,
    side TEXT NOT NULL,
    order_type TEXT NOT NULL,
    time_in_force TEXT,
    limit_price DECIMAL(20, 8),
    stop_price DECIMAL(20, 8),
    stop_condition TEXT,
    client_order_id TEXT,
    valid_before TEXT,
    comment TEXT,
    
    -- Данные исполнения
    order_id TEXT,
    exec_id TEXT,
    status TEXT NOT NULL,
    filled_quantity DECIMAL(20, 8) DEFAULT 0,
    avg_price DECIMAL(20, 8),
    
    -- Временные метки
    transact_at TIMESTAMP,
    accept_at TIMESTAMP,
    withdraw_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Прочие данные
    legs JSONB,
    sltp_order JSONB,
    triggered_order_id TEXT,
    metadata JSONB,
    
    CONSTRAINT valid_side CHECK (side IN ('BUY', 'SELL', 'UNKNOWN')),
    CONSTRAINT valid_order_type CHECK (order_type IN ('ORDER_TYPE_UNSPECIFIED', 'ORDER_TYPE_MARKET', 'ORDER_TYPE_LIMIT', 'ORDER_TYPE_STOP', 'ORDER_TYPE_STOP_LIMIT'))
);

CREATE INDEX idx_finam_orders_robot_id ON finam_orders(robot_id);
CREATE INDEX idx_finam_orders_order_id ON finam_orders(order_id);
CREATE INDEX idx_finam_orders_status ON finam_orders(status);
CREATE INDEX idx_finam_orders_created_at ON finam_orders(created_at);
```

### Структуры и обертки
```golang
// FinamOrderWrapper представляет Order для хранения в БД
type FinamOrderWrapper struct {
    // Основные поля
    AccountId     string          `db:"account_id" json:"account_id"`
    Symbol        string          `db:"symbol" json:"symbol"`
    Quantity      decimal.Decimal `db:"quantity" json:"quantity"`
    Side          string          `db:"side" json:"side"`           // long/short
    OrderType     string          `db:"order_type" json:"order_type"` // market/limit/stop/stop_limit
    TimeInForce   string          `db:"time_in_force" json:"time_in_force"`
    LimitPrice    decimal.Decimal `db:"limit_price" json:"limit_price"`
    StopPrice     decimal.Decimal `db:"stop_price" json:"stop_price"`
    StopCondition string          `db:"stop_condition" json:"stop_condition"`
    ClientOrderId string          `db:"client_order_id" json:"client_order_id"`
    ValidBefore   string          `db:"valid_before" json:"valid_before"`
    Comment       string          `db:"comment" json:"comment"`
    
    // Дополнительные поля для хранения в БД
    ID            uuid.UUID       `db:"id" json:"id"`
    RobotID       uuid.UUID       `db:"robot_id" json:"robot_id"`
    RunID         *uuid.UUID      `db:"run_id" json:"run_id,omitempty"`
    PositionID    *uuid.UUID      `db:"position_id" json:"position_id,omitempty"`
    
    // Данные об исполнении
    OrderId       string          `db:"order_id" json:"order_id"`
    ExecId        string          `db:"exec_id" json:"exec_id"`
    Status        string          `db:"status" json:"status"`
    FilledQuantity decimal.Decimal `db:"filled_quantity" json:"filled_quantity"`
    AvgPrice      decimal.Decimal `db:"avg_price" json:"avg_price"`
    
    // Временные метки
    TransactAt    *time.Time      `db:"transact_at" json:"transact_at,omitempty"`
    AcceptAt      *time.Time      `db:"accept_at" json:"accept_at,omitempty"`
    WithdrawAt    *time.Time      `db:"withdraw_at" json:"withdraw_at,omitempty"`
    CreatedAt     time.Time       `db:"created_at" json:"created_at"`
    UpdatedAt     time.Time       `db:"updated_at" json:"updated_at"`
    
    // Прочие данные
    Legs          []byte          `db:"legs" json:"legs,omitempty"`         // JSON сериализованные Legs
    SLTPOrder     []byte          `db:"sltp_order" json:"sltp_order,omitempty"` // JSON сериализованный SLTPOrder
    TriggeredOrderId string       `db:"triggered_order_id" json:"triggered_order_id,omitempty"`
    Metadata      map[string]any  `db:"metadata" json:"metadata,omitempty"`
}

// TableName возвращает имя таблицы
func (FinamOrderWrapper) TableName() string {
    return "finam_orders"
}

// ===== FinamOrderStateWrapper - обертка для хранения OrderState в БД =====

// FinamOrderStateWrapper представляет OrderState для хранения в БД
type FinamOrderStateWrapper struct {
    // Основные поля из OrderState
    OrderId          string          `db:"order_id" json:"order_id"`
    ExecId           string          `db:"exec_id" json:"exec_id"`
    Status           string          `db:"status" json:"status"`
    TransactAt       *time.Time      `db:"transact_at" json:"transact_at,omitempty"`
    AcceptAt         *time.Time      `db:"accept_at" json:"accept_at,omitempty"`
    WithdrawAt       *time.Time      `db:"withdraw_at" json:"withdraw_at,omitempty"`
    InitialQuantity  decimal.Decimal `db:"initial_quantity" json:"initial_quantity"`
    ExecutedQuantity decimal.Decimal `db:"executed_quantity" json:"executed_quantity"`
    RemainingQuantity decimal.Decimal `db:"remaining_quantity" json:"remaining_quantity"`
    TriggeredOrderId string          `db:"triggered_order_id" json:"triggered_order_id,omitempty"`
    
    // Ссылки на другие таблицы
    ID               uuid.UUID       `db:"id" json:"id"`
    RobotID          uuid.UUID       `db:"robot_id" json:"robot_id"`
    RunID            *uuid.UUID      `db:"run_id" json:"run_id,omitempty"`
    PositionID       *uuid.UUID      `db:"position_id" json:"position_id,omitempty"`
    
    // Связанный ордер (хранится как JSONB)
    OrderData        []byte          `db:"order_data" json:"order_data,omitempty"` // JSON сериализованный Order
    
    // SLTP информация
    SLTPOrderData    []byte          `db:"sltp_order_data" json:"sltp_order_data,omitempty"`
    
    // Временные метки
    CreatedAt        time.Time       `db:"created_at" json:"created_at"`
    UpdatedAt        time.Time       `db:"updated_at" json:"updated_at"`
}

// TableName возвращает имя таблицы
func (FinamOrderStateWrapper) TableName() string {
    return "finam_order_states"
}

// ===== Конвертеры для FinamOrder =====

// FromFinamOrder конвертирует Finam Order в FinamOrderWrapper
func FromFinamOrder(order *finamOrders.Order, robotID uuid.UUID, runID, positionID *uuid.UUID) *FinamOrderWrapper {
    wrapper := &FinamOrderWrapper{
        ID:             uuid.New(),
        RobotID:        robotID,
        RunID:          runID,
        PositionID:     positionID,
        AccountId:      order.GetAccountId(),
        Symbol:         order.GetSymbol(),
        Side:           order.GetSide().String(),
        OrderType:      order.GetType().String(),
        TimeInForce:    order.GetTimeInForce().String(),
        ClientOrderId:  order.GetClientOrderId(),
        ValidBefore:    order.GetValidBefore().String(),
        Comment:        order.GetComment(),
        Status:         "new",
        CreatedAt:      time.Now(),
        UpdatedAt:      time.Now(),
        Metadata:       make(map[string]any),
    }
    
    // Количество
    if q := order.GetQuantity(); q != nil {
        wrapper.Quantity = *q
    }
    
    // Цены
    if lp := order.GetLimitPrice(); lp != nil {
        wrapper.LimitPrice = *lp
    }
    if sp := order.GetStopPrice(); sp != nil {
        wrapper.StopPrice = *sp
    }
    
    // StopCondition
    if sc := order.GetStopCondition(); sc != 0 {
        wrapper.StopCondition = sc.String()
    }
    
    // Legs - сериализуем в JSON
    if legs := order.GetLegs(); len(legs) > 0 {
        if data, err := json.Marshal(legs); err == nil {
            wrapper.Legs = data
        }
    }
    
    return wrapper
}

// ToFinamOrder конвертирует FinamOrderWrapper обратно в Finam Order
func (w *FinamOrderWrapper) ToFinamOrder() (*finamOrders.Order, error) {
    order := &finamOrders.Order{
        AccountId:      w.AccountId,
        Symbol:         w.Symbol,
        ClientOrderId:  w.ClientOrderId,
        Comment:        w.Comment,
    }
    
    // Количество
    if !w.Quantity.IsZero() {
        order.Quantity = &w.Quantity
    }
    
    // Сторона
    if side, ok := finamOrders.Side_value[w.Side]; ok {
        order.Side = finamOrders.Side(side)
    }
    
    // Тип ордера
    if orderType, ok := finamOrders.OrderType_value[w.OrderType]; ok {
        order.Type = finamOrders.OrderType(orderType)
    }
    
    // TimeInForce
    if tif, ok := finamOrders.TimeInForce_value[w.TimeInForce]; ok {
        order.TimeInForce = finamOrders.TimeInForce(tif)
    }
    
    // Цены
    if !w.LimitPrice.IsZero() {
        order.LimitPrice = &w.LimitPrice
    }
    if !w.StopPrice.IsZero() {
        order.StopPrice = &w.StopPrice
    }
    
    // StopCondition
    if sc, ok := finamOrders.StopCondition_value[w.StopCondition]; ok && sc != 0 {
        order.StopCondition = finamOrders.StopCondition(sc)
    }
    
    // ValidBefore
    if vb, ok := finamOrders.ValidBefore_value[w.ValidBefore]; ok && vb != 0 {
        order.ValidBefore = finamOrders.ValidBefore(vb)
    }
    
    // Legs - десериализуем из JSON
    if len(w.Legs) > 0 {
        var legs []*finamOrders.Leg
        if err := json.Unmarshal(w.Legs, &legs); err == nil {
            order.Legs = legs
        }
    }
    
    return order, nil
}

// ===== Конвертеры для OrderState =====

// FromFinamOrderState конвертирует Finam OrderState в FinamOrderStateWrapper
func FromFinamOrderState(state *finamOrders.OrderState, robotID uuid.UUID, runID, positionID *uuid.UUID) *FinamOrderStateWrapper {
    wrapper := &FinamOrderStateWrapper{
        ID:               uuid.New(),
        RobotID:          robotID,
        RunID:            runID,
        PositionID:       positionID,
        OrderId:          state.GetOrderId(),
        ExecId:           state.GetExecId(),
        Status:           state.GetStatus().String(),
        TriggeredOrderId: state.GetTriggeredOrderId(),
        CreatedAt:        time.Now(),
        UpdatedAt:        time.Now(),
    }
    
    // Временные метки
    if t := state.GetTransactAt(); t != nil {
        ts := t.AsTime()
        wrapper.TransactAt = &ts
    }
    if t := state.GetAcceptAt(); t != nil {
        ts := t.AsTime()
        wrapper.AcceptAt = &ts
    }
    if t := state.GetWithdrawAt(); t != nil {
        ts := t.AsTime()
        wrapper.WithdrawAt = &ts
    }
    
    // Количества
    if iq := state.GetInitialQuantity(); iq != nil {
        wrapper.InitialQuantity = *iq
    }
    if eq := state.GetExecutedQuantity(); eq != nil {
        wrapper.ExecutedQuantity = *eq
    }
    if rq := state.GetRemainingQuantity(); rq != nil {
        wrapper.RemainingQuantity = *rq
    }
    
    // Order - сериализуем в JSON
    if order := state.GetOrder(); order != nil {
        if data, err := json.Marshal(order); err == nil {
            wrapper.OrderData = data
        }
    }
    
    // SLTPOrder - сериализуем в JSON
    if sltp := state.GetSltpOrder(); sltp != nil {
        if data, err := json.Marshal(sltp); err == nil {
            wrapper.SLTPOrderData = data
        }
    }
    
    return wrapper
}

// ToFinamOrderState конвертирует FinamOrderStateWrapper обратно в Finam OrderState
func (w *FinamOrderStateWrapper) ToFinamOrderState() (*finamOrders.OrderState, error) {
    state := &finamOrders.OrderState{
        OrderId:          w.OrderId,
        ExecId:           w.ExecId,
        TriggeredOrderId: w.TriggeredOrderId,
    }
    
    // Статус
    if status, ok := finamOrders.OrderStatus_value[w.Status]; ok {
        state.Status = finamOrders.OrderStatus(status)
    }
    
    // Временные метки
    if w.TransactAt != nil {
        state.TransactAt = timestamppb.New(*w.TransactAt)
    }
    if w.AcceptAt != nil {
        state.AcceptAt = timestamppb.New(*w.AcceptAt)
    }
    if w.WithdrawAt != nil {
        state.WithdrawAt = timestamppb.New(*w.WithdrawAt)
    }
    
    // Количества
    if !w.InitialQuantity.IsZero() {
        state.InitialQuantity = &w.InitialQuantity
    }
    if !w.ExecutedQuantity.IsZero() {
        state.ExecutedQuantity = &w.ExecutedQuantity
    }
    if !w.RemainingQuantity.IsZero() {
        state.RemainingQuantity = &w.RemainingQuantity
    }
    
    // Order - десериализуем из JSON
    if len(w.OrderData) > 0 {
        var order finamOrders.Order
        if err := json.Unmarshal(w.OrderData, &order); err == nil {
            state.Order = &order
        }
    }
    
    // SLTPOrder - десериализуем из JSON
    if len(w.SLTPOrderData) > 0 {
        var sltp finamOrders.SLTPOrder
        if err := json.Unmarshal(w.SLTPOrderData, &sltp); err == nil {
            state.SltpOrder = &sltp
        }
    }
    
    return state, nil
}

// ===== SQL интерфейсы для работы с decimal.Decimal в БД =====

// Value реализует driver.Valuer для decimal.Decimal
func (d *CustomDecimal) Value() (driver.Value, error) {
    if d == nil {
        return nil, nil
    }
    return d.Decimal.String(), nil
}

// Scan реализует sql.Scanner для decimal.Decimal
func (d *CustomDecimal) Scan(value interface{}) error {
    if value == nil {
        return nil
    }
    
    var s string
    switch v := value.(type) {
    case string:
        s = v
    case []byte:
        s = string(v)
    default:
        return fmt.Errorf("cannot scan %T into CustomDecimal", value)
    }
    
    dec, err := decimal.NewFromString(s)
    if err != nil {
        return err
    }
    d.Decimal = dec
    return nil
}

// CustomDecimal обертка для decimal.Decimal с поддержкой SQL
type CustomDecimal struct {
    decimal.Decimal
}
```

###

```golang

```
