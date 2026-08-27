package trading_system

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RunManager — менеджер запусков робота (R2, AC-HAPPY.4/5/6, AC-EDGE.4).
// Баланс/PnL на реальном пути остаются NULL (не заполняются).
type RunManager struct {
	runs *store.RobotRunStore
}

// NewRunManager создаёт RunManager.
func NewRunManager(runs *store.RobotRunStore) *RunManager {
	return &RunManager{runs: runs}
}

// StartRun закрывает «зависшие» running-запуски робота (AC-EDGE.4) и создаёт новый в статусе
// started (AC-HAPPY.4). Возвращает созданный запуск.
func (m *RunManager) StartRun(ctx context.Context, robotID string, startedAt time.Time) (*store.RobotRun, error) {
	if _, err := m.runs.CloseStuckRuns(ctx, robotID, startedAt); err != nil {
		return nil, errors.Wrap(err, "failed to close stuck runs")
	}
	run := &store.RobotRun{RobotID: robotID, Status: store.RobotRunStarted, StartedAt: startedAt}
	if err := m.runs.CreateRun(ctx, run); err != nil {
		return nil, errors.Wrap(err, "failed to create robot run")
	}
	return run, nil
}

// MarkRunning переводит запуск в статус running.
func (m *RunManager) MarkRunning(ctx context.Context, runID string) error {
	if err := m.runs.MarkRunRunning(ctx, runID); err != nil {
		return errors.Wrapf(err, "failed to mark run %s running", runID)
	}
	return nil
}

// Finish завершает запуск заданным статусом с причиной/ошибкой (AC-HAPPY.5/6).
func (m *RunManager) Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	if err := m.runs.FinishRun(ctx, runID, status, exitReason, errorMessage, finishedAt); err != nil {
		return errors.Wrapf(err, "failed to finish run %s", runID)
	}
	return nil
}
