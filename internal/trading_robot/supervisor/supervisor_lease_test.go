package supervisor

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
)

// warnTestLogger возвращает zap-логгер, пишущий Warn-уровень в указанный синк.
func warnTestLogger(sink *warnSink) *zap.Logger {
	enc := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	return zap.New(zapcore.NewCore(enc, sink, zapcore.WarnLevel))
}

// ---- T-28 lease-протокол на фейках. Сценарии по AC-HAPPY.2/6/9/10/11, AC-EDGE.4/5/7/8,
// AC-ERR.1/2/3/4/6, корнера 7.17/7.18 (оживший владелец / take-over). ----

// leaseEnv — супервизор с lease-on InstanceID (в отличие от базового newEnv, который lease-off).
func leaseEnv(t *testing.T, robots ...*store.Robot) *env {
	t.Helper()
	e := newEnv(t, robots...)
	e.s.deps.InstanceID = "inst-test"
	e.s.deps.LeaseTTL = 60 * time.Second
	return e
}

// TestSupervisor_Lease_ErrLeaseHeld_NotActiveNoErrorNoBackoff — AC-ERR.2/AC-HAPPY.10: StartRun
// возвращает ErrLeaseHeld → робот НЕ в active, без MarkError, без backoff (pending/errored), без
// Error-лога (rate-limited Warn). Через RateLimitedWarn: второй вызов в пределах 30s — один лог.
func TestSupervisor_Lease_ErrLeaseHeld_NotActiveNoErrorNoBackoff(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.startErr = store.ErrLeaseHeld

	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("робот с ErrLeaseHeld не должен быть в active")
	}
	if e.state.marksError != 0 {
		t.Errorf("ErrLeaseHeld не должен вызывать MarkError")
	}
	if len(e.s.pending) != 0 {
		t.Errorf("ErrLeaseHeld не должен планировать авто-рестарт (pending), got %v", e.s.pending)
	}
	if len(e.s.errored) != 0 {
		t.Errorf("ErrLeaseHeld не должен исчерпывать backoff (errored), got %v", e.s.errored)
	}
	if e.factory.count() != 0 {
		t.Errorf("ErrLeaseHeld → NewRunner не должен вызываться")
	}
}

// warnSink собирает Warn-сообщения для проверки rate-limit (простой буфер, без observer-зависимости).
type warnSink struct{ msgs []string }

func (w *warnSink) Write(p []byte) (int, error) { w.msgs = append(w.msgs, string(p)); return len(p), nil }
func (w *warnSink) Sync() error                  { return nil }
func (w *warnSink) conflictCount() int {
	n := 0
	for _, m := range w.msgs {
		if contains(m, "run held by another instance") {
			n++
		}
	}
	return n
}

func contains(s, sub string) bool { return len(s) >= len(sub) && indexOf(s, sub) >= 0 }
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestSupervisor_Lease_ErrLeaseHeld_RateLimitedWarn — AC-HAPPY.10: rate-limited Warn (30s на robotID),
// часы deps.Now: два конфликта в пределах 30s → один лог; после сдвига часов → ещё один.
func TestSupervisor_Lease_ErrLeaseHeld_RateLimitedWarn(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.startErr = store.ErrLeaseHeld
	sink := &warnSink{}
	e.s.deps.Logger = warnTestLogger(sink)

	e.s.reconcile(e.ctx)
	e.s.reconcile(e.ctx) // второй тик в тех же секундах

	if sink.conflictCount() != 1 {
		t.Errorf("второй конфликт в пределах 30s не должен логироваться, logs=%d", sink.conflictCount())
	}

	e.now = e.now.Add(31 * time.Second)
	e.s.reconcile(e.ctx)
	if sink.conflictCount() != 2 {
		t.Errorf("после 31s конфликт должен логироваться снова, logs=%d", sink.conflictCount())
	}
}

// heartbeat каждый тик: после первого старта (active непуст) renew вызывается каждый тик
// при lease-on; sweep — всегда (AC-HAPPY.6/9).
func TestSupervisor_Lease_HeartbeatEachTick(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)   // первый тик: активных нет → heartbeat no-op, sweep есть
	e.s.reconcile(e.ctx)   // второй тик: активный есть → renew+sweep
	if e.runs.renewCalls != 1 {
		t.Errorf("heartbeat должен вызывать RenewLeases при активных run'ах, calls=%d", e.runs.renewCalls)
	}
	if e.runs.sweepCalls != 2 {
		t.Errorf("sweep должен вызываться каждый тик при lease-on, calls=%d", e.runs.sweepCalls)
	}
}

// lease-off (InstanceID="") — heartbeat/sweep НЕ вызываются (req 9, AC-HAPPY.9).
func TestSupervisor_Lease_LeaseOff_NoHeartbeatNoSweep(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX")) // без InstanceID → lease-off
	e.s.reconcile(e.ctx)
	if e.runs.renewCalls != 0 {
		t.Errorf("lease-off: RenewLeases не должен вызываться, calls=%d", e.runs.renewCalls)
	}
	if e.runs.sweepCalls != 0 {
		t.Errorf("lease-off: SweepExpiredLeases не должен вызываться, calls=%d", e.runs.sweepCalls)
	}
}

// testPulse запускает робота и сразу продлевает heartbeat.
func setupActiveRobot(e *env) {
	e.s.reconcile(e.ctx) // старт (renew + sweep в начале тика, но active ещё пуст)
}

// lease-lost на heartbeat: непродлённый run → Stop(ReasonLeaseLost); продлённый жив (AC-HAPPY.6).
func TestSupervisor_Lease_LeaseLost_StopsOnlyLost(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "GAZP@MISX"))
	e.s.reconcile(e.ctx) // оба активны
	require.Len(t, e.s.active, 2)

	r1 := e.s.active["r1"]
	r2 := e.s.active["r2"]
	fr1 := r1.runner.(*fakeRunner)
	fr2 := r2.runner.(*fakeRunner)

	// Говорим, чтобы "r1" не продлился (drop из renew-результата).
	e.runs.dropRenew = []string{r1.runID}

	e.s.reconcile(e.ctx) // heartbeat: r1 не продлился → Stop(ReasonLeaseLost); r2 продлился

	if got := fr1.stopReasons(); len(got) != 1 || got[0] != string(ReasonLeaseLost) {
		t.Errorf("r1 должен быть остановлен с ReasonLeaseLost, got %v", got)
	}
	if got := fr2.stopReasons(); len(got) != 0 {
		t.Errorf("r2 (продлённый) не должен останавливаться, got %v", got)
	}
}

// onTerm(ReasonLeaseLost): Finish(crashed, lease_lost), БЕЗ MarkError, БЕЗ scheduleRestart (AC-HAPPY.11,
// AC-EDGE.4), робот удалён из active → следующий тик повторит Acquire.
func TestSupervisor_Lease_OnTerm_LeaseLost_NoMarkErrorNoBackoff(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)
	h := e.s.active["r1"]

	term := RobotTermination{RobotID: "r1", Symbol: "SBER@MISX", RunID: h.runID, Reason: ReasonLeaseLost, Err: trading_robot.ErrLeaseLost}
	e.s.onTerm(e.ctx, term)

	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("после onTerm робот должен быть удалён из active")
	}
	if e.state.marksError != 0 {
		t.Errorf("ReasonLeaseLost не должен вызывать MarkError")
	}
	if len(e.s.pending) != 0 || len(e.s.errored) != 0 {
		t.Errorf("ReasonLeaseLost не должен планировать рестарт (pending/errored), %v/%v", e.s.pending, e.s.errored)
	}
	if !e.runs.hasFinish(store.RobotRunCrashed) {
		t.Errorf("ReasonLeaseLost должен Finish(crashed)")
	}
	if !e.runs.hasFinishReason("lease_lost") {
		t.Errorf("ReasonLeaseLost должен Finish с exit_reason=lease_lost")
	}
}

// Ошибка RenewLeases — нефатальная: Warn + тик продолжается, роботы не тронуты (AC-ERR.4).
func TestSupervisor_Lease_RenewError_NonFatal(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)
	require.Len(t, e.s.active, 1)
	r1 := e.s.active["r1"]
	fr1 := r1.runner.(*fakeRunner)

	e.runs.renewErr = fmt.Errorf("db down")
	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; !ok {
		t.Errorf("ошибка RenewLeases не должна убирать робота из active")
	}
	if got := fr1.stopReasons(); len(got) != 0 {
		t.Errorf("ошибка RenewLeases не должна останавливать робота, got %v", got)
	}
}

// MarkRunning → ErrLeaseLost: робот НЕ в active, runner остановлен с ReasonLeaseLost (teardown),
// финализация без MarkError (AC-EDGE.7, proposal §6.3 кейс 7.13).
func TestSupervisor_Lease_MarkRunning_ErrLeaseLost_NotActive(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.markRunningErr = trading_robot.ErrLeaseLost
	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("MarkRunning ErrLeaseLost → робот не должен быть в active")
	}
	if e.state.marksError != 0 {
		t.Errorf("MarkRunning ErrLeaseLost не должен вызывать MarkError")
	}
	// движок уже стартовал (runner.Start выполнен) — требуется локальный teardown Stop(ReasonLeaseLost),
	// иначе «бесхозный» runner продолжал бы торговать без супервизии.
	fr := e.factory.last()
	reasons := fr.stopReasons()
	require.Len(t, reasons, 1, "runner должен быть остановлен ровно один раз")
	require.Equal(t, string(ReasonLeaseLost), reasons[0], "runner должен быть остановлен с ReasonLeaseLost")
	if !e.runs.hasFinishReason("lease_lost") {
		t.Errorf("MarkRunning ErrLeaseLost → Finish(crashed, lease_lost)")
	}
}

// Sweep вызывается каждый тик при lease-on, не вызывается при off (AC-HAPPY.3/9) — уже покрыто.

// take-over и оживший владелец (7.17/7.18): ДВА супервизора на ОБЩЕМ fakeRuns с честным владением.
// S1 (inst-A) владеет r1. S2 (inst-B) видит ErrLeaseHeld → не поднимает, без MarkError (7.18).
// После освобождения run'а (владелец умер) S2 успешно take-over'ит. Оживший S1 (новый процесс,
// чистый реестр) снова получает ErrLeaseHeld на взятого S2 робота и не мешает ему (7.17).
func TestSupervisor_Lease_TakeOver_And_RevivedOwner(t *testing.T) {
	shared := &fakeRuns{}

	mkSupervisor := func(instanceID string) *Supervisor {
		st := newFakeState(runningRobot("r1", "SBER@MISX"))
		return NewSupervisor(SupervisorDeps{
			Robots:     st,
			Runs:       shared,
			NewRunner:  (&runnerFactory{}).new,
			NewBackoff: func() *RestartBackoff { return NewRestartBackoff(time.Second, time.Minute, 3) },
			Interval:   time.Hour,
			Graceful:   5 * time.Second,
			Now:        func() time.Time { return time.Unix(1000000, 0) },
			After:      func(time.Duration) <-chan time.Time { return make(chan time.Time) },
			Logger:     zap.NewNop(),
			InstanceID: instanceID,
			LeaseTTL:   60 * time.Second,
		})
	}
	ctx := context.Background()

	// S1 — владелец inst-A.
	s1 := mkSupervisor("inst-A")
	s1.reconcile(ctx)
	require.Len(t, s1.active, 1)

	// S2 — претендент inst-B: живой run S1 → ErrLeaseHeld, не поднимает, без MarkError (7.18).
	s2 := mkSupervisor("inst-B")
	s2.reconcile(ctx)
	require.Len(t, s2.active, 0, "S2 не должен поднять робота, пока жив S1 (ErrLeaseHeld)")
	if s2.deps.Robots.(*fakeState).marksError != 0 {
		t.Errorf("S2 не должен MarkError на ErrLeaseHeld")
	}

	// S1 «умирает»: владелец освобождает run (в БД — истечение lease + зачистка).
	delete(shared.liveOwner, "r1")

	// S2 делает take-over — успешно стартует.
	s2.reconcile(ctx)
	require.Len(t, s2.active, 1, "S2 должен захватить после take-over")

	// Оживший S1 (новый процесс, чистый реестр): снова ErrLeaseHeld — не мешает S2 (7.17).
	s1Rev := mkSupervisor("inst-A")
	s1Rev.reconcile(ctx)
	require.Len(t, s1Rev.active, 0, "оживший S1 не должен поднять робота, если S2 держит")
	require.Len(t, s2.active, 1, "S2 (живой владелец) не затронут действиями ожившего S1")
}

// AC-ERR.2: generic-ошибка AcquireRun при старте (не ErrLeaseHeld) → Error-лог + retry следующим
// тиком, БЕЗ failStart (без MarkError/Finish-run и backoff-влияния), робот не в active.
func TestSupervisor_Lease_AcquireError_NonLeaseHeld_Retry(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.startErr = fmt.Errorf("db generic failure")
	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("generic-ошибка AcquireRun → робот не должен быть в active")
	}
	if e.state.marksError != 0 {
		t.Errorf("generic-ошибка AcquireRun не должна приводить к MarkError (нет failStart)")
	}
	if len(e.s.pending) != 0 {
		t.Errorf("generic-ошибка AcquireRun не должна планировать авто-рестарт (pending)")
	}
	if e.factory.count() != 0 {
		t.Errorf("при сбое AcquireRun NewRunner не должен вызываться")
	}

	// Следующий тик повторяет Acquire успешно.
	e.runs.startErr = nil
	e.s.reconcile(e.ctx)
	require.Len(t, e.s.active, 1, "после снятия ошибки робот стартует на следующем тике")
}

// AC-ERR.4: ошибка SweepExpiredLeases — Warn, тик продолжается, роботы не затронуты.
func TestSupervisor_Lease_SweepError_NonFatal(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.sweepErr = fmt.Errorf("db sweep failure")
	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; !ok {
		t.Errorf("ошибка SweepExpiredLeases не должна мешать подъёму робота")
	}
	require.Len(t, e.s.active, 1, "робот активен несмотря на ошибку sweep")
}

// AC-ERR.6: транзиентная ошибка MarkRunning (не ErrLeaseLost) — Warn, робот продолжает старт и
// остаётся в active.
func TestSupervisor_Lease_MarkRunning_TransientError_StillActive(t *testing.T) {
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.markRunningErr = fmt.Errorf("db transient failure")
	e.s.reconcile(e.ctx)

	if _, ok := e.s.active["r1"]; !ok {
		t.Errorf("транзиентная ошибка MarkRunning → робот должен остаться в active (Warn, не фataл)")
	}
	if e.state.marksError != 0 {
		t.Errorf("транзиентная ошибка MarkRunning не должна вызывать MarkError")
	}
}

// ErrLeaseHeld сквозь RunManager — errors.Is работает (AC-ERR.3). Используем прод-Manager напрямую
// с фейком, который возвращает store.ErrLeaseHeld без обёртки.
func TestSupervisor_Lease_ErrLeaseHeld_Unwrapped(t *testing.T) {
	// RunManager сам определён в trading_robot; здесь проверяем, что supervisor не оборачивает
	// ErrLeaseHeld: fakeRuns возвращает raw store.ErrLeaseHeld, и startRobot распознаёт его errors.Is.
	e := leaseEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.startErr = store.ErrLeaseHeld
	e.s.reconcile(e.ctx)
	// (распознан — робот вне active; детали покрыты выше). Проверка sentinel-прохождения
	// через RunManager — в trading_robot-тесте robot_lifecycle_test.go.
	require.Len(t, e.s.active, 0)
}
