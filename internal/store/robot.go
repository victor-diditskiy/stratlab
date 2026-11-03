package store

import (
	"encoding/json"
	"time"
)

// RobotStatus — статус робота в реестре (R1.2)
type RobotStatus string

const (
	RobotStatusStopped     RobotStatus = "stopped"
	RobotStatusRunning     RobotStatus = "running"
	RobotStatusError       RobotStatus = "error"
	RobotStatusPendingStop RobotStatus = "pending_stop"
	// RobotStatusTerminated — робот штатно остановлен вместе с ПРОЦЕССОМ (graceful shutdown по сигналу).
	// Отличие от stopped (ручной стоп конкретного робота из backoffice): terminated НЕ воскрешается
	// вручную, а ВОССТАНАВЛИВАЕТСЯ перезапуском рантайма — seed (EnsureRunning) переводит его обратно
	// в running при следующем развёртывании (CreateOrGetByName ставит status=running).
	RobotStatusTerminated RobotStatus = "terminated"
)

// Robot — робот в реестре (R1)
type Robot struct {
	ID           string          // uuid
	AccountID    string          // непрозрачный id торгового счёта; часть identity
	Name         string          // уникальное человеко-читаемое имя; ключ саморегистрации
	StrategyType string          // тип стратегии
	Symbol       string          // единый формат тикер@борд (например CRU6@RTSX)
	Exchange     string          // исполнительная площадка/брокер, по умолчанию "finam"
	Status       RobotStatus     // текущий статус
	Config       json.RawMessage // маршализованная стратегическая конфигурация (FuturesUniversalClassicConfig)
	Metadata     json.RawMessage // произвольные метаданные (JSONB)
	LastRunAt    *time.Time      // время последнего запуска
	LastError    *string         // текст последней ошибки
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
