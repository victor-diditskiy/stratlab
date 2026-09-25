package supervisor

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

// Фейки для unit-тестов ЖЦ супервизора (t-24, задача 4.1). Тесты управляют reconcile/onTerm/
// gracefulShutdown напрямую (white-box, тот же пакет) — детерминированно, без реального тикера.

// fakeState — RobotState: желаемое состояние + запись MarkStopped/MarkError/MarkTerminated
// (обновляет статусы, чтобы следующий ListRunning отражал результат — как реальная БД).
type fakeState struct {
	mu              sync.Mutex
	robots          map[string]*store.Robot
	readErr         error
	marksStopped    int
	marksError      int
	marksTerminated int
}

func newFakeState(robots ...*store.Robot) *fakeState {
	m := make(map[string]*store.Robot, len(robots))
	for _, r := range robots {
		c := *r
		m[r.ID] = &c
	}
	return &fakeState{robots: m}
}

func (f *fakeState) ListRunning(ctx context.Context) ([]*store.Robot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.readErr != nil {
		return nil, f.readErr
	}
	out := make([]*store.Robot, 0, len(f.robots))
	for _, r := range f.robots {
		c := *r
		out = append(out, &c)
	}
	return out, nil
}

func (f *fakeState) MarkStopped(ctx context.Context, robotID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marksStopped++
	if r, ok := f.robots[robotID]; ok {
		r.Status = store.RobotStatusStopped
	}
	return nil
}

func (f *fakeState) MarkError(ctx context.Context, robotID, message string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marksError++
	if r, ok := f.robots[robotID]; ok {
		r.Status = store.RobotStatusError
		r.LastError = &message
	}
	return nil
}

func (f *fakeState) MarkTerminated(ctx context.Context, robotID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marksTerminated++
	if r, ok := f.robots[robotID]; ok {
		r.Status = store.RobotStatusTerminated
	}
	return nil
}

func (f *fakeState) MarkRunning(ctx context.Context, robotID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r, ok := f.robots[robotID]; ok {
		r.Status = store.RobotStatusRunning
	}
	return nil
}

// setDesired задаёт желаемое состояние одного робота.
func (f *fakeState) setDesired(id string, r *store.Robot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.robots[id] = r
}

type finishedRun struct {
	status store.RobotRunStatus
	reason string
}

// fakeRuns — RunLifecycle.
type fakeRuns struct {
	mu               sync.Mutex
	runSeq           int
	startErr         error
	markRunningErr   error // owner-guard промах: ErrLeaseLost → робот не в active
	renewErr         error
	sweepErr         error
	dropRenew        []string // принудительно «непродлённые» id (исключаются из результата renew)
	// liveOwner — честное кросс-супервизорное владение (robotID → владеющий instanceID).
	// Если живой run'а робота уже принадлежит ДРУГОМУ владельцу, StartRun → ErrLeaseHeld (как БД,
	// сценарии 7.17/7.18). Пустая → всегда успешный захват (lease-off/простой).
	liveOwner map[string]string
	// ownersByRun — runID → владеющий instanceID (для честного AmIOwner по runID, t-30).
	ownersByRun    map[string]string
	amIOwnerErr    error   // принудительный сбой AmIOwner (AC-ERR.5)
	amIOwnerResult *bool   // принудительный результат AmIOwner; nil → честная проверка
	markRunningCalls int
	renewCalls       int
	sweepCalls       int
	amIOwnerCalls    int
	finishes         []finishedRun
	// finishCtxCanceled — финализации на отменённом ctx (антипаттерн graceful-финализации).
	finishCtxCanceled int
}

func (f *fakeRuns) StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.startErr != nil {
		return nil, f.startErr
	}
	if owner, ok := f.liveOwner[robotID]; ok && owner != "" && owner != ownerInstance {
		return nil, store.ErrLeaseHeld // живой run'а робота держит другой рантайм
	}
	owner := ownerInstance
	if owner == "" {
		owner = "<off>"
	}
	f.runSeq++
	run := &store.RobotRun{ID: fmt.Sprintf("run-%d", f.runSeq), RobotID: robotID, OwnerInstance: &owner}
	if f.ownersByRun == nil {
		f.ownersByRun = make(map[string]string)
	}
	f.ownersByRun[run.ID] = ownerInstance
	if ownerInstance != "" {
		if f.liveOwner == nil {
			f.liveOwner = make(map[string]string)
		}
		f.liveOwner[robotID] = ownerInstance
	}
	return run, nil
}

// AmIOwner — честная проверка владения run'ом по перехваченным StartRun-захватам (t-30).
// amIOwnerResult/amIOwnerErr принудительно управляют результатом (AC-ERR.5).
func (f *fakeRuns) AmIOwner(ctx context.Context, runID, ownerInstance string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.amIOwnerCalls++
	if f.amIOwnerErr != nil {
		return false, f.amIOwnerErr
	}
	if f.amIOwnerResult != nil {
		return *f.amIOwnerResult, nil
	}
	return f.ownersByRun[runID] == ownerInstance, nil
}

func (f *fakeRuns) MarkRunning(ctx context.Context, runID, ownerInstance string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.markRunningCalls++
	return f.markRunningErr
}

func (f *fakeRuns) RenewLeases(ctx context.Context, runIDs []string, ownerInstance string, leaseTTL time.Duration) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renewCalls++
	if f.renewErr != nil {
		return nil, f.renewErr
	}
	drop := make(map[string]struct{}, len(f.dropRenew))
	for _, id := range f.dropRenew {
		drop[id] = struct{}{}
	}
	res := make([]string, 0, len(runIDs))
	for _, id := range runIDs {
		if _, ok := drop[id]; !ok {
			res = append(res, id)
		}
	}
	return res, nil
}

func (f *fakeRuns) SweepExpiredLeases(ctx context.Context) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sweepCalls++
	if f.sweepErr != nil {
		return 0, f.sweepErr
	}
	return 0, nil
}

func (f *fakeRuns) Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ctx.Err() != nil {
		// Финализация на отменённом ctx: в проде это упавший UPDATE (lease не релизнут,
		// ErrLeaseHeld после перезапуска) — считаем и проваливаем проверку в тестах.
		f.finishCtxCanceled++
		return nil
	}
	reason := ""
	if exitReason != nil {
		reason = *exitReason
	}
	f.finishes = append(f.finishes, finishedRun{status: status, reason: reason})
	return nil
}

// finishCtxCanceledCount — число финализаций, выполненных на отменённом контексте.
func (f *fakeRuns) finishCtxCanceledCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.finishCtxCanceled
}

func (f *fakeRuns) hasFinish(status store.RobotRunStatus) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ff := range f.finishes {
		if ff.status == status {
			return true
		}
	}
	return false
}

func (f *fakeRuns) finishCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.finishes)
}

func (f *fakeRuns) hasFinishReason(reason string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ff := range f.finishes {
		if ff.reason == reason {
			return true
		}
	}
	return false
}

// fakeBus — BusCloser.
type fakeBus struct {
	mu         sync.Mutex
	closeCalls int
}

func (f *fakeBus) Close(ctx context.Context, timeout time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeCalls++
	return nil
}

// runnerFactory — NewRunner: возвращает свежий fakeRunner на каждый вызов (как прод-проводка) и
// запоминает созданные для инспекции. err — принудительный сбой NewRunner.
type runnerFactory struct {
	mu      sync.Mutex
	created []*fakeRunner
	err     error
}

func (f *runnerFactory) new(robot *store.Robot) (RobotRunner, error) {
	if f.err != nil {
		return nil, f.err
	}
	r := newFakeRunner()
	f.mu.Lock()
	f.created = append(f.created, r)
	f.mu.Unlock()
	return r, nil
}

func (f *runnerFactory) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.created)
}

func (f *runnerFactory) last() *fakeRunner {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.created) == 0 {
		return nil
	}
	return f.created[len(f.created)-1]
}

// fakeRunner — RobotRunner: controllable Start/Done/Stop; terminate доставляет ровно одно событие
// и закрывает канал (как продакшн *Runner).
type fakeRunner struct {
	startErr  error
	mu        sync.Mutex
	stopCalls []string
	done      chan RobotTermination
	doneOnce  sync.Once
	health    engine.HealthInfo // t-26 (E.16): хелс-снимок для up/ready (ErrChOpen по умолч. true)
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{done: make(chan RobotTermination, 1)}
}

func (f *fakeRunner) Start(ctx context.Context, robot *store.Robot, runID string) error {
	return f.startErr
}
func (f *fakeRunner) Stop(reason TerminationReason, err error) {
	f.mu.Lock()
	f.stopCalls = append(f.stopCalls, string(reason))
	f.mu.Unlock()
}
func (f *fakeRunner) Done() <-chan RobotTermination { return f.done }
func (f *fakeRunner) Errors() <-chan error          { return nil }
// HealthSnapshot — фейковый хелс-снимок (t-26, E.16): по умолчанию жив (ErrChOpen=true), без свечей
// (LastProcessedAt zero → бутстрап). Поля можно переопределить через fakeRunner снимком.
func (f *fakeRunner) HealthSnapshot() engine.HealthInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	h := f.health
	if h.ErrChOpen == false && h.LoopAlive == false && h.LastProcessedAt.IsZero() {
		h.ErrChOpen = true // default: движок жив, если тест не задал явный снимок
	}
	return h
}

// terminate доставляет итоговое событие и закрывает done (идемпотентно).
func (f *fakeRunner) terminate(term RobotTermination) {
	f.doneOnce.Do(func() {
		f.done <- term
		close(f.done)
	})
}

func (f *fakeRunner) stopReasons() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.stopCalls...)
}

// env — испытательный стенд супервизора на фейках.
type env struct {
	s       *Supervisor
	state   *fakeState
	runs    *fakeRuns
	bus     *fakeBus
	factory *runnerFactory
	now     time.Time
	ctx     context.Context

	erroredHookCalls int // Задача 3: счётчик вызовов ErroredHook (переход в errored)
}

// newEnv создаёт стенд. backoff: step=1s, max=1m, limit=3.
func newEnv(t *testing.T, robots ...*store.Robot) *env {
	t.Helper()
	state := newFakeState(robots...)
	runs := &fakeRuns{}
	bus := &fakeBus{}
	fac := &runnerFactory{}
	e := &env{
		state: state, runs: runs, bus: bus, factory: fac,
		now: time.Unix(1000000, 0),
	}
	deps := SupervisorDeps{
		Robots:     state,
		Runs:       runs,
		Bus:        bus,
		NewRunner:  fac.new,
		NewBackoff: func() *RestartBackoff { return NewRestartBackoff(time.Second, time.Minute, 3) },
		Interval:   time.Hour, // большой: тикер в прямых вызовах не вмешивается
		Graceful:   5 * time.Second,
		Now:        func() time.Time { return e.now },
		After: func(time.Duration) <-chan time.Time {
			ch := make(chan time.Time)
			return ch // не стреляет: graceful ждёт Done, а не таймаут
		},
		Logger: zap.NewNop(),
		// Задача 3: хук перехода в errored — считаем вызовы для проверки алерта/метрики.
		ErroredHook: func(_, _ string) { e.erroredHookCalls++ },
	}
	e.s = NewSupervisor(deps)
	e.ctx = context.Background()
	return e
}

func runningRobot(id, symbol string) *store.Robot {
	return &store.Robot{ID: id, Name: id, Symbol: symbol, Exchange: "finam", Status: store.RobotStatusRunning}
}

func terminatedRobot(id, symbol string) *store.Robot {
	return &store.Robot{ID: id, Name: id, Symbol: symbol, Exchange: "finam", Status: store.RobotStatusTerminated}
}

// ---- Реконсиляция: подъём running (AC-HAPPY.3/15) ----

func TestSupervisor_Reconcile_StartsRunningRobot(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))

	e.s.reconcile(e.ctx)

	if e.factory.count() != 1 {
		t.Fatalf("NewRunner вызван %d раз, ожидался 1", e.factory.count())
	}
	if e.runs.markRunningCalls != 1 {
		t.Errorf("MarkRunning не вызван")
	}
	if _, ok := e.s.active["r1"]; !ok {
		t.Errorf("робот должен быть активен после реконсиляции")
	}
	if len(e.s.pending) != 0 || len(e.s.errored) != 0 {
		t.Errorf("после успешного старта не должно быть pending/errored: %v/%v", e.s.pending, e.s.errored)
	}
}

// TestSupervisor_Reconcile_RestoresTerminated — восстановление terminated перезапуском рантайма:
// reconcile поднимает робота с желаемым terminated (процессный стоп по сигналу) и приводит статус БД
// обратно в running (MarkRunning), чтобы желаемое состояние не отставало от факта. В отличие от
// stopped (ручной стоп) — не воскрешается.
func TestSupervisor_Reconcile_RestoresTerminated(t *testing.T) {
	e := newEnv(t, terminatedRobot("r1", "SBER@MISX"))

	e.s.reconcile(e.ctx)

	if e.factory.count() != 1 {
		t.Fatalf("terminated-робот должен быть поднят reconcile-стартом, NewRunner=%d", e.factory.count())
	}
	if _, ok := e.s.active["r1"]; !ok {
		t.Errorf("robot должен быть активен после реконсиляции")
	}
	if got := e.state.robots["r1"].Status; got != store.RobotStatusRunning {
		t.Errorf("после восстановления желаемое состояние должно стать running, got=%s", got)
	}
}

// TestSupervisor_Reconcile_DoesNotStartStopped — AC-HAPPY.17/уважение ручного стопа: робот в stopped
// НЕ поднимается reconcile-стартом (в отличие от terminated).
func TestSupervisor_Reconcile_DoesNotStartStopped(t *testing.T) {
	e := newEnv(t, &store.Robot{ID: "r1", Name: "r1", Symbol: "SBER@MISX", Exchange: "finam", Status: store.RobotStatusStopped})

	e.s.reconcile(e.ctx)

	if e.factory.count() != 0 {
		t.Fatalf("stopped-робот не должен стартовать, NewRunner=%d", e.factory.count())
	}
}

// TestSupervisor_Reconcile_StableNoop — AC-HAPPY.15: два тика подряд с running-желаемым не стартуют дважды.
func TestSupervisor_Reconcile_StableNoop(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))

	e.s.reconcile(e.ctx) // старт
	e.s.reconcile(e.ctx) // no-op

	if e.factory.count() != 1 {
		t.Errorf("NewRunner вызван %d раз, ожидался 1 (стабильный тик — no-op)", e.factory.count())
	}
	if e.runs.runSeq != 1 {
		t.Errorf("StartRun вызван %d раз, ожидался 1", e.runs.runSeq)
	}
}

// TestSupervisor_Reconcile_ReadErrorSkipTick — AC-ERR.7: сбой чтения желаемого → warn + skip, не паника.
func TestSupervisor_Reconcile_ReadErrorSkipTick(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.state.readErr = fmt.Errorf("db down")

	e.s.reconcile(e.ctx) // не должен паниковать

	if e.factory.count() != 0 {
		t.Errorf("при сбое чтения не должно быть стартов, NewRunner=%d", e.factory.count())
	}
}

// TestSupervisor_Reconcile_StartFailure_MarksError — AC-EDGE.1/AC-ERR.8: сбой старта → MarkError + backoff.
func TestSupervisor_Reconcile_StartFailure_MarksError(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.factory.err = fmt.Errorf("build runner failed")

	e.s.reconcile(e.ctx)

	if e.state.marksError != 1 {
		t.Errorf("MarkError не вызван при сбое старта")
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("сбойный старт не должен оставлять активного робота")
	}
	if _, ok := e.s.pending["r1"]; !ok {
		t.Errorf("должен быть запланирован авто-рестарт (pending) после сбоя старта")
	}
	if e.runs.finishCount() != 1 {
		t.Errorf("Finish не вызван для сбойного старта, n=%d", e.runs.finishCount())
	}
	if !e.runs.hasFinish(store.RobotRunCrashed) {
		t.Errorf("сбой старта должен завершить run статусом crashed")
	}
}

// TestSupervisor_Reconcile_StartFailure_NonOwner_SkipsFinalization — t-30 AC-EDGE.5: невладелец
// (run перехвачен соседом) при сбое старта НЕ Finish'ит чужой run и НЕ пишет MarkError/backoff;
// финализацию довершает владелец.
func TestSupervisor_Reconcile_StartFailure_NonOwner_SkipsFinalization(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.factory.err = fmt.Errorf("build runner failed")
	notOwner := false
	e.runs.amIOwnerResult = &notOwner

	e.s.reconcile(e.ctx)

	if e.state.marksError != 0 {
		t.Errorf("невладелец не должен писать MarkError, got=%d", e.state.marksError)
	}
	if e.runs.finishCount() != 0 {
		t.Errorf("невладелец не должен Finish'ить чужой run, finishes=%v", e.runs.finishes)
	}
	if _, ok := e.s.pending["r1"]; ok {
		t.Errorf("невладелец не должен планировать авто-рестарт (pending)")
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("сбойный старт не должен оставлять активного робота")
	}
}

// TestSupervisor_Reconcile_StartFailure_AmIOwnerError_Conservative — t-30 AC-ERR.5: сбой AmIOwner при
// финализации сбоя старта → консервативный пропуск (не писать статус/run), процесс не падает.
func TestSupervisor_Reconcile_StartFailure_AmIOwnerError_Conservative(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.factory.err = fmt.Errorf("build runner failed")
	e.runs.amIOwnerErr = fmt.Errorf("db down")

	e.s.reconcile(e.ctx)

	if e.state.marksError != 0 {
		t.Errorf("при сбое AmIOwner статус не пишется, got=%d", e.state.marksError)
	}
	if e.runs.finishCount() != 0 {
		t.Errorf("при сбое AmIOwner run не финализируется, finishes=%v", e.runs.finishes)
	}
}

// TestSupervisor_OnTerm_NonOwner_SkipsFinalization — t-30 AC-EDGE.5: невладелец в onTerm (стоп/краш)
// НЕ Finish'ит чужой run и НЕ пишет MarkStopped/MarkError; стейл-handle снимается из active.
func TestSupervisor_OnTerm_NonOwner_SkipsFinalization(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx) // старт: создаёт run "run-1" и handle в active
	notOwner := false
	e.runs.amIOwnerResult = &notOwner

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Symbol: "SBER@MISX", RunID: "run-1", Reason: ReasonStopped})

	if e.runs.finishCount() != 0 {
		t.Errorf("невладелец не должен Finish'ить чужой run, finishes=%v", e.runs.finishes)
	}
	if e.state.marksStopped != 0 || e.state.marksError != 0 {
		t.Errorf("невладелец не должен писать статус, got marksStopped=%d marksError=%d",
			e.state.marksStopped, e.state.marksError)
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("стейл-handle невладельца должен быть снят из active")
	}
}

// TestSupervisor_AutoRestartAfterCrash — AC-HAPPY.9/AC-ERR.1, AC-EDGE.12: краш → Finish(crashed)+MarkError
// + авто-рестарт по backoff после истечения задержки.
func TestSupervisor_AutoRestartAfterCrash(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx) // старт

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Symbol: "SBER@MISX", RunID: "run-1", Reason: ReasonCrash, Err: fmt.Errorf("boom")})

	if e.state.marksError != 1 {
		t.Errorf("краш должен привести к MarkError")
	}
	if !e.runs.hasFinish(store.RobotRunCrashed) {
		t.Errorf("краш должен завершить run статусом crashed, finishes=%v", e.runs.finishes)
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("крашеный робот не должен быть активен")
	}
	intent, ok := e.s.pending["r1"]
	if !ok {
		t.Fatalf("должен быть запланирован авто-рестарт")
	}
	if !intent.at.After(e.now) {
		t.Errorf("pending-время должно быть в будущем")
	}

	// Истечение backoff → рестарт на следующем тике (желаемое всё ещё running).
	e.now = e.now.Add(2 * time.Second)
	e.s.reconcile(e.ctx)
	if e.factory.count() != 2 {
		t.Errorf("после истечения backoff должен быть повторный старт, NewRunner=%d", e.factory.count())
	}
}

// TestSupervisor_BackoffLimit_StaysError — AC-HAPPY.10: исчерпание limit → error без авто-рестарта.
func TestSupervisor_BackoffLimit_StaysError(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)

	// Повторные crash-рестарты с накоплением счётчика: после каждого краха сдвигаем время на заведомо
	// большую величину (больше растущего backoff 1s→2s→4s, max 1m), затем реконсиляция рестартует
	// (Часть B, fresh=false — счётчик НЕ сбрасывается).
	for i := 0; i < 3; i++ {
		last := e.factory.last()
		last.terminate(RobotTermination{RobotID: "r1", Reason: ReasonCrash})
		e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Reason: ReasonCrash})
		e.now = e.now.Add(5 * time.Minute) // гарантированно перешагивает любую backoff-задержку
		e.s.reconcile(e.ctx)
	}

	// 4-й краш → Next() исчерпал limit (3) → errored (робот активен после последнего рестарта).
	last := e.factory.last()
	last.terminate(RobotTermination{RobotID: "r1", Reason: ReasonCrash})
	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Reason: ReasonCrash})

	if !e.s.errored["r1"] {
		t.Errorf("после исчерпания лимита робот должен быть в errored")
	}
	// Задача 3: переход в errored поднимает ErroredHook (метрика на /metrics + внешний алертинг).
	if e.erroredHookCalls != 1 {
		t.Errorf("переход в errored должен вызвать ErroredHook ровно 1 раз, было %d", e.erroredHookCalls)
	}
	// Даже при running-желаемом и истёкшем времени — не рестартуем.
	before := e.factory.count()
	e.now = e.now.Add(5 * time.Minute)
	e.s.reconcile(e.ctx)
	if e.factory.count() != before {
		t.Errorf("робот в errored не должен авто-рестартовать, NewRunner=%d", e.factory.count())
	}
	if e.erroredHookCalls != 1 {
		t.Errorf("ErroredHook не должен повторно срабатывать на no-op-тике, было %d", e.erroredHookCalls)
	}
}

// TestSupervisor_LastDay_NoRestart — AC-EDGE.12/AC-ERR.2: бизнес-стоп last_day → stopped, без рестарта.
func TestSupervisor_LastDay_NoRestart(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Symbol: "SBER@MISX", RunID: "run-1", Reason: ReasonLastDay})

	if e.state.marksStopped != 1 {
		t.Errorf("last_day должен привести к MarkStopped")
	}
	if e.state.marksError != 0 {
		t.Errorf("last_day не должен приводить к MarkError")
	}
	if _, ok := e.s.pending["r1"]; ok {
		t.Errorf("last_day не должен планировать авто-рестарт")
	}
	// желаемое в фейке теперь stopped (MarkStopped обновил) → следующий reconcile не стартует.
	e.s.reconcile(e.ctx)
	if e.factory.count() != 1 {
		t.Errorf("last_day не должен рестартовать робота, NewRunner=%d", e.factory.count())
	}
}

// TestSupervisor_OnLost_AutoRestart — AC-EDGE.12: потеря цен → авто-рестарт (как краш), не stopped.
func TestSupervisor_OnLost_AutoRestart(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Reason: ReasonLost})

	if e.state.marksStopped != 0 {
		t.Errorf("lost не должен приводить к MarkStopped")
	}
	if _, ok := e.s.pending["r1"]; !ok {
		t.Errorf("lost должен планировать авто-рестарт")
	}
}

// TestSupervisor_StopByDesired — AC-HAPPY.7: смена желаемого на stopped → Stop + финализация stopped.
func TestSupervisor_StopByDesired(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)
	runner := e.factory.created[0]

	// backoffice ставит stopped
	rob := runningRobot("r1", "SBER@MISX")
	rob.Status = store.RobotStatusStopped
	e.state.setDesired("r1", rob)

	e.s.reconcile(e.ctx)
	if got := runner.stopReasons(); len(got) != 1 || got[0] != string(ReasonStopped) {
		t.Fatalf("ожидался одиночный Stop(stopped), got=%v", got)
	}

	// терминация по завершении teardown → финализация stopped.
	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", RunID: "run-1", Reason: ReasonStopped})
	if e.state.marksStopped != 1 {
		t.Errorf("стоп по желанию должен привести к MarkStopped")
	}
	if !e.runs.hasFinish(store.RobotRunStopped) {
		t.Errorf("стоп по желанию должен завершить run статусом stopped")
	}
}

// TestSupervisor_StopByIdempotent — AC-ERR.9: повторный стоп (гонка тиков) не дублирует Stop/Finish.
func TestSupervisor_StopByIdempotent(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx)
	runner := e.factory.created[0]

	rob := runningRobot("r1", "SBER@MISX")
	rob.Status = store.RobotStatusPendingStop
	e.state.setDesired("r1", rob)

	e.s.reconcile(e.ctx) // первый стоп
	e.s.reconcile(e.ctx) // повторный тик — робот в state=stopping

	if got := runner.stopReasons(); len(got) != 1 {
		t.Fatalf("повторный тик не должен дублировать Stop, got=%v", got)
	}

	// двойная финализация (два onTerm) — вторая no-op.
	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", RunID: "run-1", Reason: ReasonStopped})
	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", RunID: "run-1", Reason: ReasonStopped})
	if e.runs.finishCount() != 1 {
		t.Errorf("двойная финализация должна быть идемпотентной, Finish=%d", e.runs.finishCount())
	}
}

// TestSupervisor_StopCycle_NonOwner_NoStop — t-30 AC-EDGE.4: невладелец в STOP-цикле reconcile
// (желаемое != running, а run принадлежит другому рантайму) НЕ зовёт Stop(ReasonStopped)/MarkStopped;
// стейл-handle снимается из active.
func TestSupervisor_StopCycle_NonOwner_NoStop(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.s.reconcile(e.ctx) // старт: активный handle
	runner := e.factory.created[0]

	rob := runningRobot("r1", "SBER@MISX")
	rob.Status = store.RobotStatusStopped
	e.state.setDesired("r1", rob)
	notOwner := false
	e.runs.amIOwnerResult = &notOwner

	e.s.reconcile(e.ctx)

	if got := runner.stopReasons(); len(got) != 0 {
		t.Errorf("невладелец не должен Stop(ReasonStopped) чужого runner'а, got=%v", got)
	}
	if e.state.marksStopped != 0 {
		t.Errorf("невладелец не должен писать MarkStopped, got=%d", e.state.marksStopped)
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("стейл-handle невладельца должен быть снят из active")
	}
}

// TestSupervisor_Start_ErrLeaseHeld_NoEngineNoStatus — t-30 AC-EDGE.11: при ErrLeaseHeld на пути старта
// (робот уже владеется другим рантаймом) движок/стрим не создаются, active пуст, MarkRunning не
// вызывается, разделяемый статус не пишется — только пропуск тика.
func TestSupervisor_Start_ErrLeaseHeld_NoEngineNoStatus(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	e.runs.liveOwner = map[string]string{"r1": "inst-other"} // другой рантайм уже владеет r1

	e.s.reconcile(e.ctx)

	if e.factory.count() != 0 {
		t.Errorf("при ErrLeaseHeld движок не должен создаваться, NewRunner=%d", e.factory.count())
	}
	if e.runs.markRunningCalls != 0 {
		t.Errorf("при ErrLeaseHeld MarkRunning не должен вызываться, calls=%d", e.runs.markRunningCalls)
	}
	if _, ok := e.s.active["r1"]; ok {
		t.Errorf("при ErrLeaseHeld робот не должен регистрироваться в active")
	}
	if e.state.marksError != 0 {
		t.Errorf("при ErrLeaseHeld разделяемый статус не должен писаться, got=%d", e.state.marksError)
	}
}

// TestSupervisor_MultiCrash_Independent — AC-EDGE.11: одновременные краши N роботов финализируются независимо.
func TestSupervisor_MultiCrash_Independent(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "VTBR@MISX"))
	e.s.reconcile(e.ctx)

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", Reason: ReasonCrash})
	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r2", Reason: ReasonCrash})

	if e.state.marksError != 2 {
		t.Errorf("оба краша должны быть независимо отмечены MarkError, n=%d", e.state.marksError)
	}
	if len(e.s.pending) != 2 {
		t.Errorf("оба робота должны планировать авто-рестарt, pending=%v", e.s.pending)
	}
}

// TestSupervisor_SharedSymbol_TwoRobots — AC-HAPPY.6: два робота на один (account,symbol) стартуют оба.
func TestSupervisor_SharedSymbol_TwoRobots(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "SBER@MISX"))
	e.s.reconcile(e.ctx)

	if e.factory.count() != 2 {
		t.Errorf("оба робота на shared-symbol должны стартовать, NewRunner=%d", e.factory.count())
	}
	if len(e.s.active) != 2 {
		t.Errorf("оба должны быть активны (shared-symbol поддерживается), active=%d", len(e.s.active))
	}
}

// TestSupervisor_GracefulShutdown — AC-HAPPY.8: стоп всех + финализация terminated (не stopped!) +
// bus.Close в бюджете. Процессный стоп по сигналу → статус terminated (восстанавливается перезапуском),
// а НЕ stopped (ручной стоп, не воскрешается).
func TestSupervisor_GracefulShutdown(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "VTBR@MISX"))
	e.s.reconcile(e.ctx) // оба активны
	// моделируем штатное завершение teardown: доставляем Done каждому runner'у до graceful.
	for _, r := range e.factory.created {
		r.terminate(RobotTermination{Reason: ReasonStopped})
	}

	if err := e.s.gracefulShutdown(e.ctx); err != nil {
		t.Fatalf("graceful: %v", err)
	}

	if e.state.marksTerminated != 2 {
		t.Errorf("graceful должен MarkTerminated всех, n=%d", e.state.marksTerminated)
	}
	if e.state.marksStopped != 0 {
		t.Errorf("graceful не должен MarkStopped (это не ручной стоп), n=%d", e.state.marksStopped)
	}
	if e.bus.closeCalls != 1 {
		t.Errorf("bus.Close должен быть вызван один раз, n=%d", e.bus.closeCalls)
	}
	if len(e.s.active) != 0 {
		t.Errorf("после graceful активных быть не должно")
	}
}

// TestSupervisor_GracefulShutdown_OnCanceledCtx — graceful запускается по отмене ctx: финализация
// run'ов (Finish/MarkStopped) обязана выполниться на отменённом ctx (WithoutCancel), иначе lease живых
// run'ов не релизится и после перезапуска роботы простаивают с ErrLeaseHeld до истечения TTL.
func TestSupervisor_GracefulShutdown_OnCanceledCtx(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "VTBR@MISX"))
	e.s.reconcile(e.ctx)
	for _, r := range e.factory.created {
		r.terminate(RobotTermination{Reason: ReasonStopped})
	}

	cctx, cancel := context.WithCancel(context.Background())
	cancel() // как в проде: Run выходит по ctx.Done() и передаёт ОТМЕНЁННЫЙ ctx в graceful
	if err := e.s.gracefulShutdown(cctx); err != nil {
		t.Fatalf("graceful: %v", err)
	}

	if n := e.runs.finishCtxCanceledCount(); n != 0 {
		t.Errorf("финализация на отменённом ctx: lease не релизится (ErrLeaseHeld после рестарта), n=%d", n)
	}
	if e.runs.finishCount() != 2 {
		t.Errorf("оба run'а должны быть финализированы, n=%d", e.runs.finishCount())
	}
	if e.state.marksTerminated != 2 {
		t.Errorf("graceful на отменённом ctx должен MarkTerminated всех, n=%d", e.state.marksTerminated)
	}
	if e.bus.closeCalls != 1 {
		t.Errorf("bus.Close должен быть вызван и на отменённом ctx, n=%d", e.bus.closeCalls)
	}
}

// TestSupervisor_GracefulShutdown_TimeoutFinalizesLease — роботы, не уложившиеся в graceful-бюджет,
// финализируются crashed/shutdown_timeout: FinishRun сбрасывает lease, следующий инстанс не ждёт TTL.
func TestSupervisor_GracefulShutdown_TimeoutFinalizesLease(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"), runningRobot("r2", "VTBR@MISX"))
	e.s.reconcile(e.ctx)
	// Done не доставляем ни одному (teardown завис) и заставляем After стрелять сразу — timeout.
	e.s.deps.After = func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time, 1)
		ch <- time.Now()
		return ch
	}

	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := e.s.gracefulShutdown(cctx); err != nil {
		t.Fatalf("graceful: %v", err)
	}

	if e.runs.finishCount() != 2 {
		t.Errorf("оба run'а должны быть финализированы даже при таймауте, n=%d", e.runs.finishCount())
	}
	if !e.runs.hasFinishReason("shutdown_timeout") {
		t.Errorf("ожидалась финализация с причиной shutdown_timeout, finishes=%v", e.runs.finishes)
	}
	if n := e.runs.finishCtxCanceledCount(); n != 0 {
		t.Errorf("финализация на отменённом ctx, n=%d", n)
	}
}

// TestSupervisor_Run_Loop_Cancels — smoke: Run стартует на пустом желаемом и штатно завершается по ctx.
func TestSupervisor_Run_Loop_Cancels(t *testing.T) {
	e := newEnv(t) // без роботов
	cctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- e.s.Run(cctx) }()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился после отмены ctx")
	}
}

// ——— Задача 5: живучесть контроль-плейна (паника не роняет процесс) ———

// TestSupervisor_RunStep_RecoversPanic — Задача 5: runSafe перехватывает панику шага control-plane,
// не даёт ей выйти наружу (супервизор/процесс живы).
func TestSupervisor_RunStep_RecoversPanic(t *testing.T) {
	e := newEnv(t)
	escaped := false
	func() {
		defer func() { escaped = recover() != nil }()
		e.s.runSafe("reconcile", func() { panic("boom") })
	}()
	if escaped {
		t.Fatal("runSafe не перехватил панику шага")
	}
}

// panickingState — RobotState, первый ListRunning паникует, затем работает нормально. Имитация одного
// сбойного шага reconcile (nil-deref/бага обработки робота; Задача 5).
type panickingState struct {
	mu      sync.Mutex
	calls   int
	healthy int // успешных (непанических) вызовов ListRunning после recovery
}

func (p *panickingState) ListRunning(context.Context) ([]*store.Robot, error) {
	p.mu.Lock()
	p.calls++
	first := p.calls == 1
	p.mu.Unlock()
	if first {
		panic("reconcile boom")
	}
	p.mu.Lock()
	p.healthy++
	p.mu.Unlock()
	return nil, nil
}

func (p *panickingState) healthyCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.healthy
}

func (p *panickingState) MarkStopped(context.Context, string) error       { return nil }
func (p *panickingState) MarkError(context.Context, string, string) error { return nil }
func (p *panickingState) MarkTerminated(context.Context, string) error    { return nil }
func (p *panickingState) MarkRunning(context.Context, string) error       { return nil }

// TestSupervisor_Run_RecoversPanicInReconcile — Задача 5: паника в reconcile внутри цикл Run НЕ роняет
// .процесс/цикл; runSafe ловит её, следующий тик делает здоровый reconcile (healthy растёт). Модель
// супервизора — одна горутина цикла.
func TestSupervisor_Run_RecoversPanicInReconcile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	state := &panickingState{}
	fac := &runnerFactory{}
	s := NewSupervisor(SupervisorDeps{
		Robots:     state,
		Runs:       &fakeRuns{},
		Bus:        &fakeBus{},
		NewRunner:  fac.new,
		NewBackoff: func() *RestartBackoff { return NewRestartBackoff(time.Second, time.Minute, 3) },
		Interval:   5 * time.Millisecond,
		Graceful:   time.Second,
		Now:        time.Now,
		After:      func(d time.Duration) <-chan time.Time { return time.After(d) },
		Logger:     zap.NewNop(),
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = s.Run(ctx)
	}()

	// Паника первого тика поймана runSafe; последующие тики — здоровые reconcile (цикл жив).
	deadline := time.Now().Add(time.Second)
	for state.healthyCount() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if state.healthyCount() < 2 {
		t.Fatalf("цикл Run не восстановился после паники reconcile: healthy=%d", state.healthyCount())
	}

	cancel()
	<-done // Run завершился по отмене ctx, без паники наружу
}

// ——— t-26 (D.12): паник-счётчик shared control-plane ———

// spyPanicMetrics фиксирует инкременты паник-счётчика супервизора (IncRobot/IncShared).
type spyPanicMetrics struct {
	mu       sync.Mutex
	shares   map[string]int
	robots   map[string]int
}

func newSpyPanicMetrics() *spyPanicMetrics {
	return &spyPanicMetrics{shares: map[string]int{}, robots: map[string]int{}}
}
func (s *spyPanicMetrics) IncRobot(robotID string) {
	s.mu.Lock(); defer s.mu.Unlock(); s.robots[robotID]++
}
func (s *spyPanicMetrics) IncShared(component string) {
	s.mu.Lock(); defer s.mu.Unlock(); s.shares[component]++
}
func (s *spyPanicMetrics) shared(component string) int {
	s.mu.Lock(); defer s.mu.Unlock(); return s.shares[component]
}
func (s *spyPanicMetrics) robot(robotID string) int {
	s.mu.Lock(); defer s.mu.Unlock(); return s.robots[robotID]
}

// TestSupervisor_RunSafe_PanicCounterIncrements — паника control-plane шага через runSafe инкрементирует
// shared-паник-счётчик по компоненту "supervisor.<step>" (t-26 task-5.2, D.12, AC-HAPPY.7).
func TestSupervisor_RunSafe_PanicCounterIncrements(t *testing.T) {
	pm := newSpyPanicMetrics()
	e := newEnv(t)
	e.s.panics = pm // прозрачная инъекция: runSafe читает s.panics

	e.s.runSafe("reconcile", func() { panic("boom") })
	e.s.runSafe("onTerm", func() { panic("boom") })

	if got := pm.shared("supervisor.reconcile"); got != 1 {
		t.Fatalf("supervisor.reconcile паник-счётчик = %d, ожидался 1", got)
	}
	if got := pm.shared("supervisor.onTerm"); got != 1 {
		t.Fatalf("supervisor.onTerm паник-счётчик = %d, ожидался 1", got)
	}
	// per-робот счётчик не трогается runSafe (нет robotID) — only shared.
	if n := len(pm.robots); n != 0 {
		t.Fatalf("runSafe не должен инкрементить per-робот счётчик, получено %d robot-записей", n)
	}
}
