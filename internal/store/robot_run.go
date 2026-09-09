package store

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// RobotRunStatus — статус запуска робота (R2.2)
type RobotRunStatus string

const (
	RobotRunStarted   RobotRunStatus = "started"
	RobotRunRunning   RobotRunStatus = "running"
	RobotRunStopped   RobotRunStatus = "stopped"
	RobotRunCrashed   RobotRunStatus = "crashed"
	RobotRunCompleted RobotRunStatus = "completed"
)

// RobotRun — запись о запуске движка робота (R2)
type RobotRun struct {
	ID             string         // uuid
	RobotID        string         // связь на робота
	Status         RobotRunStatus // статус запуска
	StartedAt      time.Time
	FinishedAt     *time.Time
	ExitReason     *string          // причина остановки/выхода
	InitialBalance *decimal.Decimal // на реальном пути NULL
	FinalBalance   *decimal.Decimal // на реальном пути NULL
	Pnl            *decimal.Decimal // на реальном пути NULL
	ErrorMessage   *string          // текст ошибки при сбое
	Metadata       json.RawMessage  // произвольные метаданные (JSONB)
	OwnerInstance  *string          // владелец lease (instanceID); NULL при lease-off (T-28)
	LeaseUntil     *time.Time       // дедлайн lease; NULL при lease-off (T-28)
	CreatedAt      time.Time
}
