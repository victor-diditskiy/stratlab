package events

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestAsyncBus(t *testing.T) *AsyncBus {
	t.Helper()
	return NewAsyncBus(context.Background(), zap.NewNop())
}

func sig(robotID, symbol string) *StrategySignal {
	return &StrategySignal{RobotID: robotID, Symbol: symbol}
}

// ============================================================================
// task-1.1 — AsyncBus + Router по RobotID (AC-HAPPY.1/2, AC-EDGE.1/2)
// ============================================================================

// AC-HAPPY.1: публикация помещает сигнал в очередь робота и НЕ блокирует издателя.
func TestAsyncBus_Publish_DoesNotBlockPublisher(t *testing.T) {
	bus := newTestAsyncBus(t)
	release := make(chan struct{})
	var mu sync.Mutex
	started := false
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		mu.Lock()
		started = true
		mu.Unlock()
		<-release // воркер застрял → Publish не должен ждать его
		return nil
	}))

	done := make(chan error, 1)
	go func() { done <- bus.Publish(context.Background(), sig("robot-a", "X")) }()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("Publish заблокировал издателя (воркер ещё не закончил обработку)")
	}

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return started
	}, time.Second, time.Millisecond, "воркер робота должен обработать сигнал в своей горутине")
	close(release)
}

// AC-HAPPY.2: роутинг по RobotID — каждый робот обрабатывает только свои сигналы.
func TestAsyncBus_Routing_IsolatedPerRobot(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var gotA, gotB []string
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, s *StrategySignal) error {
		mu.Lock()
		gotA = append(gotA, s.Symbol)
		mu.Unlock()
		return nil
	}))
	require.NoError(t, bus.RegisterRobot("robot-b", "robot-b", func(_ context.Context, s *StrategySignal) error {
		mu.Lock()
		gotB = append(gotB, s.Symbol)
		mu.Unlock()
		return nil
	}))

	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "A1")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-b", "B1")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "A2")))

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(gotA) == 2 && len(gotB) == 1
	}, time.Second, time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{"A1", "A2"}, gotA, "робот A видит только свои сигналы")
	assert.Equal(t, []string{"B1"}, gotB, "робот B видит только свои сигналы")
}

// AC-EDGE.1: пустой RobotID игнорируется всеми роботами.
func TestAsyncBus_Publish_EmptyRobotID_Ignored(t *testing.T) {
	bus := newTestAsyncBus(t)
	var calls int
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		calls++
		return nil
	}))

	require.NoError(t, bus.Publish(context.Background(), sig("", "X")))              // пустой
	require.NoError(t, bus.Publish(context.Background(), sig("robot-foreign", "X"))) // чужой/незарегистрированный

	time.Sleep(30 * time.Millisecond)
	assert.Equal(t, 0, calls, "пустой/чужой RobotID не должен обрабатываться ни одним роботом")
}

// AC-EDGE.2: сигнал для неизвестного робота не обрабатывается (не мутируется книга, не размещается ордер).
func TestAsyncBus_Publish_UnknownRobot_Ignored(t *testing.T) {
	bus := newTestAsyncBus(t)
	var calls int
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		calls++
		return nil
	}))

	// робот не зарегистрирован — сигнал адресован в никуда.
	require.NoError(t, bus.Publish(context.Background(), sig("unregistered-robot", "X")))

	time.Sleep(30 * time.Millisecond)
	assert.Equal(t, 0, calls)
}

// ============================================================================
// task-1.2 — Воркер робота и жизненный цикл Start/Stop (AC-HAPPY.11, AC-EDGE.2)
// ============================================================================

// AC-HAPPY.11: после UnregisterRobot старые сигналы не обрабатываются; повторный RegisterRobot —
// без двойной доставки/двойного обработчика.
func TestAsyncBus_Unregister_StopsDelivery_And_ReRegister_NoDouble(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var calls int
	handler := func(_ context.Context, _ *StrategySignal) error {
		mu.Lock()
		calls++
		mu.Unlock()
		return nil
	}
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", handler))
	bus.UnregisterRobot("robot-a")

	// после остановки сигнал игнорируется (робот неизвестен, AC-EDGE.2)
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "X")))
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	assert.Equal(t, 0, calls, "сигнал после Unregister не должен обрабатываться")
	mu.Unlock()

	// повторный Register создаёт НОВЫЙ воркер; один сигнал → ровно один вызов (нет двойной доставки)
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", handler))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "Y")))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return calls == 1
	}, time.Second, time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	assert.Equal(t, 1, calls, "повторный Start не должен дать двойную доставку")
	mu.Unlock()
}

// RegisterRobot отклоняет повторную регистрацию того же робота (исключает второй обработчик).
func TestAsyncBus_RegisterRobot_Duplicate_Rejected(t *testing.T) {
	bus := newTestAsyncBus(t)
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error { return nil }))
	err := bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error { return nil })
	require.Error(t, err)
}

// RegisterRobot валидирует аргументы.
func TestAsyncBus_RegisterRobot_Validation(t *testing.T) {
	bus := newTestAsyncBus(t)
	require.Error(t, bus.RegisterRobot("", "", func(_ context.Context, _ *StrategySignal) error { return nil }))
	require.Error(t, bus.RegisterRobot("robot-a", "", nil))
}

// ============================================================================
// task-1.3 — Chain-gate (HOLD) + накопление без потерь (AC-HAPPY.9/10, AC-EDGE.6/7)
// ============================================================================

// AC-HAPPY.9/AC-EDGE.6: сигнал S2 символа не диспатчится, пока in-flight S1 не заакчен.
func TestAsyncBus_ChainGate_NextSignalHeldUntilAck(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var order []string
	gate := make(chan struct{})
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, s *StrategySignal) error {
		mu.Lock()
		order = append(order, "start:"+s.Symbol)
		mu.Unlock()
		if s.Symbol == "S1" {
			<-gate // S1 удерживает ack до release
		}
		mu.Lock()
		order = append(order, "done:"+s.Symbol)
		mu.Unlock()
		return nil
	}))

	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "S1")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "S2")))

	// пока S1 не заакчен, S2 не начинает обработку
	time.Sleep(40 * time.Millisecond)
	mu.Lock()
	assert.Equal(t, []string{"start:S1"}, order, "S2 не диспатчится до ack S1 (chain-gate HOLD)")
	mu.Unlock()

	close(gate) // ack S1
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(order) == 4
	}, time.Second, time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{"start:S1", "done:S1", "start:S2", "done:S2"}, order,
		"порядок S1->e1->S2->e2, а не S1->S2->e1->e2")
}

// AC-HAPPY.10/AC-EDGE.7: при большом накоплении сигналы не теряются, издатель не блокируется.
func TestAsyncBus_Accumulates_NoLoss_NoPublisherBlock(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var processed []string
	slow := make(chan struct{}) // держим первый in-flight, пока накапливаем остальные
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, s *StrategySignal) error {
		mu.Lock()
		wasFirst := len(processed) == 0
		processed = append(processed, s.Symbol)
		mu.Unlock()
		if wasFirst {
			<-slow // первый in-flight блокирует обработку → остальные накапливаются в очереди
		}
		return nil
	}))

	const n = 40
	start := time.Now()
	for i := 0; i < n; i++ {
		require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "sym")))
	}
	elapsed := time.Since(start)

	// издатель вернулся быстро, не дожидаясь 39 отложенных воркером сигналов
	assert.Less(t, elapsed, 200*time.Millisecond, "издатель не должен блокироваться при накоплении")

	close(slow) // разморозить первый in-flight → остальные дорабатываются
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(processed) == n
	}, 2*time.Second, time.Millisecond, "ни один сигнал не должен быть потерян (накопление без потерь)")
}

// AC-ERR.8: ошибка цепочки (handler вернул error) эскалируется КРИТИЧЕСКИ и останавливает обработку
// сигналов робота (потеря in-flight состояния без pgqueue = критическая, треб. 23) — не «логирует и
// продолжает».
func TestAsyncBus_ChainError_EscalatesCritical_AndStopsWorker(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var calls []string
	var fatalErr error
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a",
		func(_ context.Context, s *StrategySignal) error {
			mu.Lock()
			calls = append(calls, s.Symbol)
			mu.Unlock()
			if s.Symbol == "BAD" {
				return errors.New("chain failed")
			}
			return nil
		},
		func(err error) {
			mu.Lock()
			fatalErr = err
			mu.Unlock()
		},
	))

	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "BAD")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "GOOD")))

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatalErr != nil
	}, time.Second, time.Millisecond, "ошибка цепочки должна дойти до onFatal (критическая эскалация)")

	// после критической ошибки воркер прекращает обработку — сигнал GOOD не обрабатывается
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	assert.Error(t, fatalErr, "onFatal получает исходную ошибку цепочки")
	assert.Equal(t, []string{"BAD"}, calls, "воркер остановлен после ошибки: следующие сигналы не обрабатываются")
}

// ============================================================================
// task-1.4 — Close(ctx, timeout): drain + таймаут (AC-HAPPY.12, AC-ERR.6)
// ============================================================================

// AC-HAPPY.12: Close дренирует очередь и in-flight всех роботов перед возвратом.
func TestAsyncBus_Close_DrainsAll(t *testing.T) {
	bus := newTestAsyncBus(t)
	start := make(chan struct{})
	var mu sync.Mutex
	var processed []string
	release := make(chan struct{})
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, s *StrategySignal) error {
		<-start
		<-release // in-flight задержан
		mu.Lock()
		processed = append(processed, s.Symbol)
		mu.Unlock()
		return nil
	}))
	var muB sync.Mutex
	var processedB []string
	require.NoError(t, bus.RegisterRobot("robot-b", "robot-b", func(_ context.Context, s *StrategySignal) error {
		muB.Lock()
		processedB = append(processedB, s.Symbol)
		muB.Unlock()
		return nil
	}))

	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "A1")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "A2")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-b", "B1")))
	close(start)

	go func() {
		time.Sleep(30 * time.Millisecond)
		close(release)
	}()

	require.NoError(t, bus.Close(context.Background(), 5*time.Second))
	mu.Lock()
	muB.Lock()
	defer mu.Unlock()
	defer muB.Unlock()
	assert.Equal(t, []string{"A1", "A2"}, processed, "Close дренирует очередь робота A")
	assert.Equal(t, []string{"B1"}, processedB, "Close дренирует очередь робота B")
}

// AC-ERR.6: Close завершается по timeout, не зависая на заблокированном воркере; при таймауте
// корневой контекст отменяется, чтобы in-flight увидел ctx.Done() и мог прерваться (не течь горутиной).
func TestAsyncBus_Close_TimesOut(t *testing.T) {
	bus := newTestAsyncBus(t)
	var ctxCancelled atomic.Bool
	errCh := make(chan error, 1)
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(ctx context.Context, _ *StrategySignal) error {
		<-ctx.Done() // блок: ждём отмены корневого контекста (Close no timeout)
		ctxCancelled.Store(true)
		errCh <- ctx.Err()
		return nil
	}))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "A")))

	err := bus.Close(context.Background(), 50*time.Millisecond)
	require.Error(t, err, "Close должен завершиться по timeout при зависшем in-flight")
	assert.Contains(t, err.Error(), "drain timeout")

	// после таймаута Close отменил корневой контекст → in-flight обработчик увидел ctx.Done()
	select {
	case cerr := <-errCh:
		require.Error(t, cerr, "обработчик должен получить отменённый ctx.Err()")
		assert.True(t, ctxCancelled.Load())
	case <-time.After(time.Second):
		t.Fatal("при таймауте Close должен отменить корневой контекст (in-flight видит ctx.Done)")
	}
}

// Close идемпотентна: повторный вызов — no-op без ошибки.
func TestAsyncBus_Close_Idempotent(t *testing.T) {
	bus := newTestAsyncBus(t)
	require.NoError(t, bus.Close(context.Background(), time.Second))
	require.NoError(t, bus.Close(context.Background(), time.Second))
}

// Публикация после Close — ошибка (приём новых сигналов остановлен).
func TestAsyncBus_Publish_AfterClose_Error(t *testing.T) {
	bus := newTestAsyncBus(t)
	require.NoError(t, bus.Close(context.Background(), time.Second))
	require.Error(t, bus.Publish(context.Background(), sig("robot-a", "X")))
}

// Race-проверка: конкурентная публикация и операции жизненного цикла под -race.
func TestAsyncBus_Concurrent_NoRace(t *testing.T) {
	bus := newTestAsyncBus(t)
	ctx := context.Background()
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		return nil
	}))
	require.NoError(t, bus.RegisterRobot("robot-b", "robot-b", func(_ context.Context, _ *StrategySignal) error {
		return nil
	}))

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = bus.Publish(ctx, sig("robot-a", "X"))
				_ = bus.Publish(ctx, sig("robot-b", "Y"))
			}
		}()
	}
	wg.Wait()
	require.NoError(t, bus.Close(ctx, 5*time.Second))
}

// ============================================================================
// phase-4 — интеграция торгового пути + regression (AC-HAPPY.12, AC-ERR.6)
// ============================================================================

// AC-HAPPY.12/AC-ERR.7 (regression, 26b–26f): non-StrategySignal события (в т.ч. position.updated)
// НЕ маршрутизируются в воркер робота (треб. 1, A2): публикация PositionEvent для зарегистрированного
// робота — no-op, зарегистрированный обработчик не вызывается.
func TestAsyncBus_NonStrategySignal_NoOp_Regression(t *testing.T) {
	bus := newTestAsyncBus(t)
	var calls int
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		calls++
		return nil
	}))

	// PositionEvent (position.updated) адресуется роботу, но робот обрабатывает ТОЛЬКО StrategySignal.
	require.NoError(t, bus.Publish(context.Background(), &PositionEvent{
		RobotID: "robot-a", PositionID: "pos-1", Symbol: "X", Status: "open",
	}))
	time.Sleep(30 * time.Millisecond)
	assert.Equal(t, 0, calls, "position.updated (не StrategySignal) не должен обрабатываться воркером (no-op)")
}

// AC-HAPPY.12/AC-ERR.6: graceful shutdown — Close дренирует очередь и in-flight до возврата; после
// Close публикация новых сигналов — ошибка. Обработчик зарегистрирован с восстановлением состояния
// (в тесте — счётчик применённых), чтобы убедиться, что Close дождался полной обработки.
func TestAsyncBus_Close_DrainsWorkerChain(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var applied []string
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, s *StrategySignal) error {
		mu.Lock()
		applied = append(applied, s.Symbol)
		mu.Unlock()
		return nil
	}))

	for i := 0; i < 20; i++ {
		require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "S")))
	}
	require.NoError(t, bus.Close(context.Background(), 5*time.Second))

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 20, len(applied), "Close должен дренировать все накопленные сигналы до возврата")

	// После Close новые сигналы отклоняются (приём остановлен).
	require.Error(t, bus.Publish(context.Background(), sig("robot-a", "S")))
}

// ============================================================================
// task-5.2 (M2) — gauge глубины очереди отражает dequeue и drain (AC-HAPPY.13)
// ============================================================================

// trackingAsyncMetrics — фейк asyncMetrics, фиксирующий вызовы RobotQueueDepth.
type trackingAsyncMetrics struct {
	mu     sync.Mutex
	depths []int
}

func (m *trackingAsyncMetrics) RobotQueueDepth(_ string, n int) {
	m.mu.Lock()
	m.depths = append(m.depths, n)
	m.mu.Unlock()
}
func (m *trackingAsyncMetrics) RobotInFlight(string, int)          {}
func (m *trackingAsyncMetrics) RobotHold(string, int)              {}
func (m *trackingAsyncMetrics) RobotApplied(string)                {}
func (m *trackingAsyncMetrics) RobotWorkerObserve(string, float64) {}

// M2: после обработки и полного drain очередь опустошается — gauge обязан (а) декрементироваться
// на извлечении (popNext) и (б) при завершении воркера сбрасываться в 0 (не показывать устаревшее
// накопление).
func TestAsyncBus_QueueDepthGauge_TracksDequeueAndDrain(t *testing.T) {
	bus := NewAsyncBus(context.Background(), zap.NewNop())
	fake := &trackingAsyncMetrics{}
	bus.SetAsyncMetrics(fake) // до RegisterRobot — воркер наследует счётчик

	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a", func(_ context.Context, _ *StrategySignal) error {
		return nil
	}))

	for i := 0; i < 3; i++ {
		require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "X")))
	}
	require.NoError(t, bus.Close(context.Background(), 5*time.Second)) // полный drain → воркер завершён

	fake.mu.Lock()
	depths := append([]int(nil), fake.depths...)
	fake.mu.Unlock()

	// Несмотря на накопление (1,2,3 на enqueue), по мере обработки gauge доходит до 0:
	// popNext отчитывает len после извлечения, а завершение воркера сбрасывает в 0.
	assert.Contains(t, depths, 0, "gauge должен отражать опустошение очереди (0)")
	assert.Equal(t, 0, depths[len(depths)-1], "последнее значение gauge после drain — 0")
}

// Задача 5, п.2 (per-robot crash barrier): ПАНИКА обработчика (вместо error) преобразуется safeSignal в
// error и эскалируется как КРИТИЧЕСКАЯ ошибка цепочки (onFatal → escalate(true)) + воркер остановлен,
// очередь не продолжается. Без barrier паника обошла бы onFatal и уронила процесс.
func TestAsyncBus_ChainPanic_EscalatesCritical_AndStopsWorker(t *testing.T) {
	bus := newTestAsyncBus(t)
	var mu sync.Mutex
	var calls []string
	var fatalErr error
	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a",
		func(_ context.Context, s *StrategySignal) error {
			mu.Lock()
			calls = append(calls, s.Symbol)
			mu.Unlock()
			if s.Symbol == "BAD" {
				panic("chain boom")
			}
			return nil
		},
		func(err error) {
			mu.Lock()
			fatalErr = err
			mu.Unlock()
		},
	))

	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "BAD")))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "GOOD")))

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatalErr != nil
	}, time.Second, time.Millisecond, "паника цепочки должна дойти до onFatal (критическая эскалация)")

	// после паники воркер прекращает обработку — сигнал GOOD не обрабатывается.
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	assert.Error(t, fatalErr, "onFatal получает error (паника преобразована safeSignal)")
	assert.Contains(t, fatalErr.Error(), "panic")
	assert.Equal(t, []string{"BAD"}, calls, "воркер остановлен после паники: следующие сигналы не обрабатываются")
}

// ——— t-26 (D.11): паник-счётчик async-слоя ———

// spyPanicCounter фиксирует per-робот инкременты паник-счётчика (nil-безопасная реализация panicCounter).
type spyPanicCounter struct {
	mu    sync.Mutex
	robot string
	n     int
}

func (s *spyPanicCounter) IncRobot(robotID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.robot = robotID
	s.n++
}
func (s *spyPanicCounter) count() (string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.robot, s.n
}

// TestAsyncBus_PanicCounter_Incremented — ПАНИКА обработчика (без фактической инъекции мониторинга)
// через SetPanicCounter инкрементирует per-робот паник-счётчик (t-26 task-5.2, AC-HAPPY.7).
func TestAsyncBus_PanicCounter_Incremented(t *testing.T) {
	bus := newTestAsyncBus(t)
	spy := &spyPanicCounter{}
	bus.SetPanicCounter(spy)

	require.NoError(t, bus.RegisterRobot("robot-a", "robot-a",
		func(_ context.Context, _ *StrategySignal) error {
			panic("boom")
		},
	))
	require.NoError(t, bus.Publish(context.Background(), sig("robot-a", "BAD")))

	require.Eventually(t, func() bool {
		_, n := spy.count()
		return n == 1
	}, time.Second, time.Millisecond, "паника цепочки должна инкрементировать per-робот счётчик")

	robot, n := spy.count()
	assert.Equal(t, "robot-a", robot)
	assert.Equal(t, 1, n)
}
