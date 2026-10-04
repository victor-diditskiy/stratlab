package trading_robot

import (
	"context"
	"sync"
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
	accountID  string
	runs       *store.RobotRunStore
	metricsMu  sync.Mutex
	metricRuns map[string]store.RobotRunStatus
	metrics    runsMetrics // t-26 (J.29): учёт активных/завершённых запусков; nil → no-op
}

// NewRunManager создаёт RunManager (метрики no-op; прод-проводка через SetRunsMetrics).
func NewRunManager(accountID string, runs *store.RobotRunStore) *RunManager {
	return &RunManager{accountID: accountID, runs: runs}
}

// runsMetrics — метрики запусков (t-26, J.29/AC-HAPPY.14); реализуется *monitoring.RunMetrics.
type runsMetrics interface {
	RunActive(status store.RobotRunStatus, delta float64)
	RunFinished(status store.RobotRunStatus, exitReason string)
}

// SetRunsMetrics внедряет метрики запусков (nil → no-op). Вызывается проводкой процесса (di) один раз.
func (m *RunManager) SetRunsMetrics(rm runsMetrics) {
	if rm == nil {
		m.metrics = nil
		return
	}
	m.metrics = rm
}

// StartRun atomically захватывает lease на новый run робота (T-28 req 1/9): через AcquireRun,
// который зачищает истёкший/NULL-lease старого владельца (take-over) и ставит новый run с
// owner_instance/lease_until. Возвращает созданный запуск.
// Если живой run'а уже принадлежит живому владельцу — возвращается store.ErrLeaseHeld
// (БЕЗ оборачивания: errors.As должен доставать pq.Error 23505 через цепочку — AC-ERR.3).
func (m *RunManager) StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error) {
	run, err := m.runs.AcquireRun(ctx, m.accountID, robotID, ownerInstance, leaseTTL, startedAt)
	if err != nil {
		if errors.Is(err, store.ErrLeaseHeld) {
			return nil, err // НЕ оборачиваем — sentinel (и pq.Error) должен доставаться errors.As (AC-ERR.3)
		}
		return nil, errors.Wrap(err, "failed to acquire run for robot")
	}
	// t-26 (J.29): новый активный запуск (статус созданного run, обычно started).
	m.recordRunStatus(run.ID, run.Status)
	return run, nil
}

// MarkRunning переводит запуск в статус running, только если run'а по-прежнему принадлежит
// текущему владельцу (owner-guard, T-28 req 7, AC-HAPPY.4 / AC-EDGE.7). Промах владения
// (run зачищен соседом / перезахвачен) → sentinel ErrLeaseLost (не ошибка робота).
func (m *RunManager) MarkRunning(ctx context.Context, runID, ownerInstance string) error {
	ok, err := m.runs.MarkRunRunningGuarded(ctx, m.accountID, runID, ownerInstance)
	if err != nil {
		return errors.Wrapf(err, "failed to mark run %s running", runID)
	}
	if !ok {
		return ErrLeaseLost
	}
	// t-26 (J.29): сдвиг активного запуска started→running (гарантированный переход по контракту
	// StartRun→MarkRunning; баланс gauge держит supervisor как единственный прод-вызыватель).
	m.recordRunStatus(runID, store.RobotRunRunning)
	return nil
}

// AmIOwner возвращает true, если runID по-прежнему принадлежит ownerInstance с валидным lease
// (t-30 req 3, AC-HAPPY.3). Тонкая проводка над store.RobotRunStore.AmIOwner. Используется
// супервизором на путях финализации/teardown: только владелец живого run'а пишет финальный статус
// run'а и robots.status (t-30 req 3–6). Сбой запроса → (false, error) — вызыватель трактует
// консервативно (AC-ERR.5).
func (m *RunManager) AmIOwner(ctx context.Context, runID, ownerInstance string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	ok, err := m.runs.AmIOwner(ctx, m.accountID, runID, ownerInstance)
	if err != nil {
		return false, errors.Wrap(err, "failed to check run ownership")
	}
	return ok, nil
}

// RenewLeases продлевает lease переданных run'ов; возвращает id продлённых. run'ы, которые не
// продлились (зачищены/перезахвачены соседом), отсутствуют в результате — вызыватель трактует их
// как потерю lease (T-28 req 6, AC-HAPPY.2).
func (m *RunManager) RenewLeases(ctx context.Context, runIDs []string, ownerInstance string, leaseTTL time.Duration) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	renewed, err := m.runs.RenewLeases(ctx, m.accountID, runIDs, ownerInstance, leaseTTL)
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
	n, err := m.runs.SweepExpiredLeases(ctx, m.accountID)
	if err != nil {
		return 0, errors.Wrap(err, "failed to sweep expired robot run leases")
	}
	return n, nil
}

// Finish завершает запуск заданным статусом с причиной/ошибкой (AC-HAPPY.5/6, T-28 req 4).
func (m *RunManager) Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	if err := m.runs.FinishRun(ctx, m.accountID, runID, status, exitReason, errorMessage, finishedAt); err != nil {
		return errors.Wrapf(err, "failed to finish run %s", runID)
	}
	// t-26 (J.29/AC-HAPPY.14): запуск завершён — gauge активных по статусу убывает, counter растёт
	// (любой статус/причина). Пустая причина → нормализуется к "unknown" в метрике.
	reason := ""
	if exitReason != nil {
		reason = *exitReason
	}
	m.metricsMu.Lock()
	defer m.metricsMu.Unlock()
	if previous, tracked := m.metricRuns[runID]; tracked && m.metrics != nil {
		m.metrics.RunActive(previous, -1)
		m.metrics.RunFinished(status, reason)
		delete(m.metricRuns, runID)
	}
	return nil
}

// recordRunStatus ведёт событийный gauge только для запусков этого менеджера.
// Finish снимает предыдущий active-статус, а повторные переходы не меняют баланс.
func (m *RunManager) recordRunStatus(runID string, status store.RobotRunStatus) {
	m.metricsMu.Lock()
	defer m.metricsMu.Unlock()
	if m.metrics == nil {
		return
	}
	if m.metricRuns == nil {
		m.metricRuns = make(map[string]store.RobotRunStatus)
	}
	previous, tracked := m.metricRuns[runID]
	if tracked && previous == status {
		return
	}
	// MarkRunning не создаёт gauge чужого/уже завершённого процессного запуска.
	if !tracked && status == store.RobotRunRunning {
		return
	}
	if tracked {
		m.metrics.RunActive(previous, -1)
	}
	m.metrics.RunActive(status, 1)
	m.metricRuns[runID] = status
}
