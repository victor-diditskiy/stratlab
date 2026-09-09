package trading_robot

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// ErrLeaseLost — run'а больше не принадлежит этому рантайму (T-28, req 6/7).
// Возвращается при owner-guard-промахе MarkRunning или при потере lease на heartbeat.
// Sentinel — сравнение через errors.Is.
var ErrLeaseLost = errors.New("run lease lost")

// RunManager — менеджер запусков робота (R2, AC-HAPPY.4/5/6, T-28 req 1/6/7/9).
// Баланс/PnL на реальном пути остаются NULL (не заполняются).
type RunManager struct {
	runs *store.RobotRunStore
}

// NewRunManager создаёт RunManager.
func NewRunManager(runs *store.RobotRunStore) *RunManager {
	return &RunManager{runs: runs}
}

// StartRun atomically захватывает lease на новый run робота (T-28 req 1/9): через AcquireRun,
// который зачищает истёкший/NULL-lease старого владельца (take-over) и ставит новый run с
// owner_instance/lease_until. Возвращает созданный запуск.
// Если живой run'а уже принадлежит живому владельцу — возвращается store.ErrLeaseHeld
// (БЕЗ оборачивания: errors.As должен доставать pq.Error 23505 через цепочку — AC-ERR.3).
func (m *RunManager) StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error) {
	run, err := m.runs.AcquireRun(ctx, robotID, ownerInstance, leaseTTL, startedAt)
	if err != nil {
		if errors.Is(err, store.ErrLeaseHeld) {
			return nil, err // НЕ оборачиваем — sentinel (и pq.Error) должен доставаться errors.As (AC-ERR.3)
		}
		return nil, errors.Wrap(err, "failed to acquire run for robot")
	}
	return run, nil
}

// MarkRunning переводит запуск в статус running, только если run'а по-прежнему принадлежит
// текущему владельцу (owner-guard, T-28 req 7, AC-HAPPY.4 / AC-EDGE.7). Промах владения
// (run зачищен соседом / перезахвачен) → sentinel ErrLeaseLost (не ошибка робота).
func (m *RunManager) MarkRunning(ctx context.Context, runID, ownerInstance string) error {
	ok, err := m.runs.MarkRunRunningGuarded(ctx, runID, ownerInstance)
	if err != nil {
		return errors.Wrapf(err, "failed to mark run %s running", runID)
	}
	if !ok {
		return ErrLeaseLost
	}
	return nil
}

// RenewLeases продлевает lease переданных run'ов; возвращает id продлённых. run'ы, которые не
// продлились (зачищены/перезахвачены соседом), отсутствуют в результате — вызыватель трактует их
// как потерю lease (T-28 req 6, AC-HAPPY.2).
func (m *RunManager) RenewLeases(ctx context.Context, runIDs []string, ownerInstance string, leaseTTL time.Duration) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	renewed, err := m.runs.RenewLeases(ctx, runIDs, ownerInstance, leaseTTL)
	if err != nil {
		return nil, errors.Wrap(err, "failed to renew robot run leases")
	}
	return renewed, nil
}

// SweepExpiredLeases глобально зачищает живые run'ы с истёкшим lease (stuck-sweep, T-28 req 3).
func (m *RunManager) SweepExpiredLeases(ctx context.Context) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	n, err := m.runs.SweepExpiredLeases(ctx)
	if err != nil {
		return 0, errors.Wrap(err, "failed to sweep expired robot run leases")
	}
	return n, nil
}

// Finish завершает запуск заданным статусом с причиной/ошибкой (AC-HAPPY.5/6, T-28 req 4).
func (m *RunManager) Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	if err := m.runs.FinishRun(ctx, runID, status, exitReason, errorMessage, finishedAt); err != nil {
		return errors.Wrapf(err, "failed to finish run %s", runID)
	}
	return nil
}
