package supervisor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

const testSymbol = "CRU6@RTSX"

// ——— Фейки ———

// fakeFacade записывает порядок вызовов фасада (для проверки упорядоченного старта/teardown).
type fakeFacade struct {
	mu          sync.Mutex
	calls       []string
	loadHeldErr error
	restoreErr  error
	startErr    error
	runID       string
	exchange    string
}

func (f *fakeFacade) record(c string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, c)
}
func (f *fakeFacade) snapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeFacade) SetRunID(id string) { f.runID = id; f.record("set_run") }
func (f *fakeFacade) SetExchange(ex string) {
	f.exchange = ex
	f.record("set_exchange")
}
func (f *fakeFacade) LoadHeld(_ context.Context, _ string) error {
	f.record("load_held")
	return f.loadHeldErr
}
func (f *fakeFacade) Restore(_ context.Context, _ string) error {
	f.record("restore")
	return f.restoreErr
}
func (f *fakeFacade) Start() error { f.record("start"); return f.startErr }
func (f *fakeFacade) Stop()        { f.record("stop") }

// fakeEngine — фиктивный движок: Run возвращает управляемый errCh; по отмене ctx закрывает его,
// как настоящий движок (defer close(errChan)), чтобы наблюдатель Runner мог классифицировать teardown.
type fakeEngine struct {
	runCalled bool
	runCtx    context.Context
	runSymbol string
	errCh     chan error
	autoClose bool
}

func (e *fakeEngine) Run(ctx context.Context, symbol string) <-chan error {
	e.runCalled = true
	e.runCtx = ctx
	e.runSymbol = symbol
	if e.errCh == nil {
		e.errCh = make(chan error)
	}
	if e.autoClose {
		go func() { <-ctx.Done(); close(e.errCh) }()
	}
	return e.errCh
}
func (e *fakeEngine) SendPrice(context.Context, *store.PriceCandle) {}
func (e *fakeEngine) HealthSnapshot() engine.HealthInfo             { return engine.HealthInfo{} }
func (e *fakeEngine) setAutoClose() *fakeEngine                     { e.autoClose = true; return e }

// fakeProvider — фиктивный ценовой транспорт (shared-stream, refcount владельцев по символу):
// фиксирует ctx, вызывает onLost при поре, Release снимает владение одного робота.
type fakeProvider struct {
	mu            sync.Mutex
	runCtx        context.Context
	runCalled     bool
	subCalled     bool
	stopCalled    bool
	releaseCalled bool
	unsubCalled   bool
	runErr        error
	subErr        error
	onLost        func()
	subscriber    interface{}
	owners        int
}

func (p *fakeProvider) Run(ctx context.Context, _ string, _ marketdata.TimeFrame, _ string, onLost func()) error {
	p.mu.Lock()
	if p.runErr != nil {
		e := p.runErr
		p.mu.Unlock()
		return e
	}
	p.owners++
	p.mu.Unlock()
	p.runCalled = true
	p.runCtx = ctx
	p.onLost = onLost
	return nil
}
func (p *fakeProvider) Subscribe(sub provider.RealtimePriceSubscriber, _ string) error {
	p.subCalled = true
	p.subscriber = sub
	return p.subErr
}
func (p *fakeProvider) Release(_ context.Context, _ string) error {
	p.mu.Lock()
	if p.owners > 0 {
		p.owners--
	}
	p.mu.Unlock()
	p.releaseCalled = true
	return nil
}
func (p *fakeProvider) Unsubscribe(sub provider.RealtimePriceSubscriber, _ string) error {
	p.subscriber = sub
	p.unsubCalled = true
	return nil
}
func (p *fakeProvider) Stop(...string) error { p.stopCalled = true; return nil }

// ——— Помощники ———

// newTestRunner собирает Runner на фейках и возвращает его + фейки + robot.
func newTestRunner(t *testing.T, factory *strategyFactory, fac *fakeFacade, eng *fakeEngine, prov *fakeProvider) (*Runner, *store.Robot) {
	t.Helper()

	deps := RunnerDeps{
		BuildFacade: func(robotID, robotName, accountID string) runnerFacade { return fac },
		BuildEngine: func(context.Context, runnerFacade, engine.Strategy, string, *zap.Logger) (engine.Engine, error) {
			return eng, nil
		},
		Provider:  prov,
		Factory:   factory,
		AccountID: "acc-1",
		Timeframe: marketdata.TimeFrame_TIME_FRAME_M1,
		Logger:    zap.NewNop(),
	}
	r := NewRunner(deps)
	robot := &store.Robot{
		ID: "r1", AccountID: "acc-1", Name: "robot-1", StrategyType: "Fake",
		Symbol: testSymbol, Exchange: "finam",
	}
	return r, robot
}

// newTestFactory регистрирует фейковую стратегию типом "Fake".
func newTestFactory(t *testing.T) *strategyFactory {
	t.Helper()
	f := newStrategyFactory()
	require.NoError(t, f.Register(StrategyType("Fake"), func(*store.Robot, string) (engine.Strategy, error) {
		return fakeStrategy{}, nil
	}))
	return f
}

func startedTestRunner(t *testing.T) (*Runner, *fakeFacade, *fakeEngine, *fakeProvider, *store.Robot) {
	t.Helper()
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)
	require.NoError(t, r.Start(context.Background(), robot, "run-1"))
	return r, fac, eng, prov, robot
}

func waitDone(t *testing.T, r *Runner) RobotTermination {
	t.Helper()
	select {
	case term := <-r.Done():
		return term
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not terminate in time")
		return RobotTermination{}
	}
}

// ——— Порядок старта ———

// TestRunner_Start_Order — упорядоченный контракт старта (task-3.1): SetRunID/SetExchange → Restore →
// facade.Start → engine.Run; наблюдатель активен (Done закрывается штатным стопом); оркестр без статусов
// (у Runner нет зависимостей RobotService/RunManager — трогать их нечем).
func TestRunner_Start_Order(t *testing.T) {
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)

	// BuildEngine должен получить childCtx; сравним его с ctx, который получит provider.Run.
	var engCtx context.Context
	old := r.deps.BuildEngine
	r.deps.BuildEngine = func(ctx context.Context, f runnerFacade, s engine.Strategy, sym string, _ *zap.Logger) (engine.Engine, error) {
		engCtx = ctx
		return old(ctx, f, s, sym, zap.NewNop())
	}

	require.NoError(t, r.Start(context.Background(), robot, "run-1"))

	// Порядок фасада: set_run → set_exchange → load_held (лёгкая загрузка, БЕЗ GetOrders, AC-HAPPY-RESTORE.1)
	// → start. Тяжёлый Restore на пути старта НЕ вызывается — он ушёл в фоновую сверку (task-5.4).
	require.Equal(t, []string{"set_run", "set_exchange", "load_held", "start"}, fac.snapshot())
	assert.NotContains(t, fac.snapshot(), "restore", "Restore (GetOrders) не вызывается на пути старта")
	assert.True(t, eng.runCalled)
	assert.Equal(t, testSymbol, eng.runSymbol)
	assert.True(t, prov.runCalled)
	assert.True(t, prov.subCalled)
	// Один и тот же ctx в engine.Run и provider.Run (per-робот childCtx).
	require.NotNil(t, engCtx)
	require.NotNil(t, prov.runCtx)
	assert.Equal(t, engCtx, prov.runCtx, "engine.Run и provider.Run получают один и тот же ctx")

	// Наблюдатель активен сразу после engine.Run: штатный Stop → Done(stopped).
	r.Stop(ReasonStopped, nil)
	term := waitDone(t, r)
	assert.Equal(t, ReasonStopped, term.Reason)
	assert.Equal(t, "r1", term.RobotID)
	assert.Equal(t, testSymbol, term.Symbol)
	assert.Equal(t, "run-1", term.RunID)
}

// ——— Локальный teardown без статусов ———

// TestRunner_Stop_LocalTeardown — Stop делает ТОЛЬКО локальный teardown: cancel (движок+ценовой стрим
// снят — ctx провайдера отменён) + facade.Stop. Никаких обращений к RobotService/RunManager (их у Runner
// нет); итог — stopped для супервизора.
func TestRunner_Stop_LocalTeardown(t *testing.T) {
	r, fac, _, prov, _ := startedTestRunner(t)

	r.Stop(ReasonStopped, nil)

	// Ценовой стрим снят отменой единственного childCtx (совместного с engine).
	assert.Error(t, prov.runCtx.Err(), "ctx провайдера отменён")

	term := waitDone(t, r)
	assert.Equal(t, ReasonStopped, term.Reason)
	// Движок отписан от ценового стрима (иначе очередь продолжала бы звать SendPrice на закрытом канале).
	assert.True(t, prov.unsubCalled, "движок отписан от провайдера")
	// Фасад (воркер AsyncBus) снят в terminate — после завершения, на любой терминации.
	assert.Contains(t, fac.snapshot(), "stop", "фасад (воркер AsyncBus) снимается при стопе")
}

// TestRunner_OnLost_StopsOwnRobot — потеря ценового стрима (provider → onLost) останавливает ТОЛЬКО
// своего робота с reason=lost (изоляция per-символ, AC-EDGE.13).
func TestRunner_OnLost_StopsOwnRobot(t *testing.T) {
	r, fac, _, prov, _ := startedTestRunner(t)
	require.NotNil(t, prov.onLost, "onLost провязан провайдером")

	prov.onLost()

	term := waitDone(t, r)
	assert.Equal(t, ReasonLost, term.Reason)
	assert.Empty(t, term.Err)
	assert.True(t, prov.unsubCalled, "движок отписан от провайдера при потере стрима")
	assert.Contains(t, fac.snapshot(), "stop", "фасад (воркер AsyncBus) снимается при потере стрима")
}

// ——— Классификация терминаций ———

// TestRunner_CrashTermination — значение в errCh (не BizStop) → crash. Локальный teardown снимает и
// воркер фасада (UnregisterRobot): иначе при авто-рестарте RegisterRobot вернёт «already registered»
// (аномалия logs6 — двойной Start на краше).
func TestRunner_CrashTermination(t *testing.T) {
	r, fac, eng, prov, _ := startedTestRunner(t)
	eng.errCh <- errors.New("boom")
	term := waitDone(t, r)
	assert.Equal(t, ReasonCrash, term.Reason)
	require.NotNil(t, term.Err)
	assert.Contains(t, term.Err.Error(), "boom")
	assert.True(t, prov.unsubCalled, "движок отписан от провайдера при краше")
	assert.Contains(t, fac.snapshot(), "stop", "фасад (воркер AsyncBus) снимается при краше")
}

// TestRunner_BizStopTermination — engine.BizStop в errCh → last_day (без авто-рестарта).
func TestRunner_BizStopTermination(t *testing.T) {
	r, _, eng, prov, _ := startedTestRunner(t)
	eng.errCh <- &engine.BizStop{Symbol: testSymbol}
	term := waitDone(t, r)
	assert.Equal(t, ReasonLastDay, term.Reason)
	require.NotNil(t, term.Err)
	assert.True(t, prov.unsubCalled, "движок отписан от провайдера при last_day")
}

// ——— Сбои старта = локальный rollback ———

// TestRunner_ProviderRunError — провайдер не смог поднять стрим: старт фатален, rollback снимает
// фасад и воркер; движок завершён (cancel) — наблюдатель отдаёт stopped.
func TestRunner_ProviderRunError(t *testing.T) {
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{runErr: errors.New("provider down")}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)

	err := r.Start(context.Background(), robot, "run-1")
	require.Error(t, err)
	assert.Contains(t, fac.snapshot(), "stop", "rollback снимает фасад")
	term := waitDone(t, r)
	assert.Equal(t, ReasonStopped, term.Reason)
}

// TestRunner_ProviderSubscribeError — стрим поднят, но подписка движка не удалась: старт фатален,
// отпускается ТОЛЬКО своё владение (Release), НЕ Stop — общий стрим символа для соседних роботов
// не гасится (shared-stream).
func TestRunner_ProviderSubscribeError(t *testing.T) {
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{subErr: errors.New("already subscribed")}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)

	err := r.Start(context.Background(), robot, "run-1")
	require.Error(t, err)
	assert.True(t, prov.releaseCalled, "своё владение отпускается Release")
	assert.False(t, prov.stopCalled, "Stop НЕ вызывается — не гасит общий стрим")
	assert.Contains(t, fac.snapshot(), "stop")
	term := waitDone(t, r)
	assert.Equal(t, ReasonStopped, term.Reason)
}

// TestRunner_TwoRobotsSameSymbol_BothStart — два робота на ОДИН (account,symbol) стартуют корректно
// (shared-stream: оба присоединяются к общему ценовому потоку, у каждого свой движок/фасад); стоп
// первого НЕ гасит стрим и не роняет второго (треб. t-24, shared-символ).
func TestRunner_TwoRobotsSameSymbol_BothStart(t *testing.T) {
	prov := &fakeProvider{}
	rockA := &fakeFacade{}
	rockB := &fakeFacade{}
	engA, engB := (&fakeEngine{}).setAutoClose(), (&fakeEngine{}).setAutoClose()
	factory := newTestFactory(t)

	robotA := &store.Robot{ID: "rA", AccountID: "acc-1", StrategyType: "Fake", Symbol: testSymbol, Exchange: "finam"}
	robotB := &store.Robot{ID: "rB", AccountID: "acc-1", StrategyType: "Fake", Symbol: testSymbol, Exchange: "finam"}

	mk := func(fac *fakeFacade, eng *fakeEngine) *Runner {
		return NewRunner(RunnerDeps{
			BuildFacade: func(string, string, string) runnerFacade { return fac },
			BuildEngine: func(context.Context, runnerFacade, engine.Strategy, string, *zap.Logger) (engine.Engine, error) {
				return eng, nil
			},
			Provider: prov, Factory: factory,
			AccountID: "acc-1", Timeframe: marketdata.TimeFrame_TIME_FRAME_M1, Logger: zap.NewNop(),
		})
	}
	rA := mk(rockA, engA)
	rB := mk(rockB, engB)

	require.NoError(t, rA.Start(context.Background(), robotA, "run-A"))
	require.NoError(t, rB.Start(context.Background(), robotB, "run-B"))

	// Оба фасада стартовали (по порядку), движки запущены.
	assert.Contains(t, rockA.snapshot(), "start")
	assert.Contains(t, rockB.snapshot(), "start")
	assert.True(t, engA.runCalled)
	assert.True(t, engB.runCalled)
	assert.True(t, prov.subCalled)

	// Стоп первого робота: локальный teardown, НЕ трогает общий стрим и не роняет B.
	rA.Stop(ReasonStopped, nil)
	term := waitDone(t, rA)
	assert.Equal(t, ReasonStopped, term.Reason)
	assert.False(t, prov.stopCalled, "стоп одного робота не гасит общий стрим символа")
	select {
	case <-rB.Done():
		t.Fatal("второй робот не должен завершиться при стопе первого")
	default:
	}
}

// TestRunner_StrategyError — сбой создания стратегии (фабрика): старт фатален ДО facade.Start (фасад не
// регистрирует воркера), rollback снимает созданный фасад; наблюдателя нет — Done не эмитит.
func TestRunner_StrategyError(t *testing.T) {
	factory := newStrategyFactory()
	require.NoError(t, factory.Register(StrategyType("Fake"), func(*store.Robot, string) (engine.Strategy, error) {
		return nil, errors.New("strategy build failed")
	}))
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{}
	r, robot := newTestRunner(t, factory, fac, eng, prov)

	err := r.Start(context.Background(), robot, "run-1")
	require.Error(t, err)
	require.NotContains(t, fac.snapshot(), "start", "фасад не стартует без стратегии")
	assert.Contains(t, fac.snapshot(), "stop")
	select {
	case <-r.Done():
		t.Fatal("Done не должен эмитить: наблюдатель не запускался")
	default:
	}
}

// TestRunner_EngineBuildError — сбой engine.New: старт фатален, rollback полный.
func TestRunner_EngineBuildError(t *testing.T) {
	fac := &fakeFacade{}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)
	r.deps.BuildEngine = func(context.Context, runnerFacade, engine.Strategy, string, *zap.Logger) (engine.Engine, error) {
		return nil, errors.New("engine build failed")
	}

	err := r.Start(context.Background(), robot, "run-1")
	require.Error(t, err)
	assert.Contains(t, fac.snapshot(), "stop")
}

// TestRunner_LoadHeldError — сбой лёгкой загрузки (LoadHeld): старт фатален, rollback снимает созданный фасад.
func TestRunner_LoadHeldError(t *testing.T) {
	fac := &fakeFacade{loadHeldErr: errors.New("db down")}
	eng := (&fakeEngine{}).setAutoClose()
	prov := &fakeProvider{}
	r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)

	err := r.Start(context.Background(), robot, "run-1")
	require.Error(t, err)
	assert.Contains(t, fac.snapshot(), "stop")
}

// TestRunner_Attrs — геттеры атрибутов после Start.
func TestRunner_Attrs(t *testing.T) {
	r, _, _, _, _ := startedTestRunner(t)
	assert.Equal(t, "r1", r.RobotID())
	assert.Equal(t, testSymbol, r.Symbol())
	assert.Equal(t, "run-1", r.RunID())
}

// ——— Фоновая сверка (converge, t-32 task-5.4) ———

// Примечание: стрим заявок счёта из Runner убран намеренно — его потребитель PositionBook (роль стрима
// #-уровень процесса: provider.Start при композиции, Stop при остановке). Соответствующие сценарии
// (идемпотентный Start, process-level подписка хендлера, onLost → ре-арм всех гейтов) тестируются на
// уровне провайдера (order_stream/order_stream_provider_test.go) и книги (book: ResetAllGates).

// ——— t-42 (баг №4, task-3.2): интервал сверки 1 мин + детерминированный стартовый джиттер ———

// TestConverge_DefaultInterval — AC-HAPPY.7: defaultConvergeInterval = 1 мин (применяется при <=0 в deps).
func TestConverge_DefaultInterval(t *testing.T) {
	require.Equal(t, time.Minute, defaultConvergeInterval, "фоновая сверка по умолчанию — раз в минуту (t-42)")
}

// TestConverge_JitterOffsetsStart — AC-HAPPY.7: convergeStartJitter даёт ДЕТЕРМИНИРОВАННЫЕ различимые
// стартовые тики для разных роботов (не синхронно) и стабилен для одного робота (не от time.Now()).
func TestConverge_JitterOffsetsStart(t *testing.T) {
	interval := time.Minute
	j1 := convergeStartJitter("robot-1", interval)
	j2 := convergeStartJitter("robot-2", interval)

	require.NotEqual(t, j1, j2, "разные роботы — разные стартовые смещения (не синхронно)")
	require.True(t, j1 >= 0 && j1 < interval, "смещение внутри интервала")
	require.True(t, j2 >= 0 && j2 < interval, "смещение внутри интервала")

	// Детерминированность: повторный вызов того же robotID даёт то же смещение (стабильный тест).
	require.Equal(t, j1, convergeStartJitter("robot-1", interval))
	require.Equal(t, j2, convergeStartJitter("robot-2", interval))
}

func TestT63R11RunnerScope(t *testing.T) {
	t.Run("AC_SEC_003", func(t *testing.T) {
		fac := &fakeFacade{}
		eng := (&fakeEngine{}).setAutoClose()
		prov := &fakeProvider{}
		r, robot := newTestRunner(t, newTestFactory(t), fac, eng, prov)
		builds := 0
		build := r.deps.BuildFacade
		r.deps.BuildFacade = func(id, name, account string) runnerFacade { builds++; return build(id, name, account) }
		foreign := *robot
		foreign.AccountID = "B"
		require.Error(t, r.Start(context.Background(), &foreign, "foreign-run"))
		require.Zero(t, builds)
		require.Empty(t, fac.snapshot())
		require.False(t, eng.runCalled)
		require.False(t, prov.runCalled)
		require.False(t, prov.subCalled)
		require.NoError(t, r.Start(context.Background(), robot, "own-run"))
		require.Equal(t, 1, builds)
		require.True(t, eng.runCalled)
		require.True(t, prov.runCalled)
		r.Stop(ReasonStopped, nil)
		require.Equal(t, "own-run", waitDone(t, r).RunID)
	})
}
