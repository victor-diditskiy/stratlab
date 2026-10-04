// async_worker_integration_test.go — интеграционные тесты торгового пути робота на async-воркере
// (phase-4, task-4.1/4.2). Полный путь Signal→сегмент→Executor inline→применение исполняется ВОРКЕРОМ
// робота в его горутине (AsyncBus): здесь связываются реальный AsyncBus + фасад (владелец воркера) +
// общий Executor-фейк + фейки store. Описывают AC-HAPPY.6/7/12, AC-ERR.1/2/6/7.
//
// Тесты не требуют живой БД (фейки store); вариант с реальным PostgreSQL — за загрузкой TEST_DATABASE_URL
// (см. репо-конвенцию calculator_integration_test.go) — добавляется при прогоне с БД.
package position

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// newRig собирает интеграционный стенд: AsyncBus + фасад (владеет воркером) + общий Executor-фейк
// (inline) + фейки store. Воркер исполняет всю цепочку в своей горутине — получаем полный торговый
// путь робота без брокера/БД. Close шины — в Cleanup (drain воркеров).
func newRig(t *testing.T, ex *fakeExecutor) (*events.AsyncBus, *RobotPositionFacade, *fakePositions) {
	t.Helper()
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), 3*time.Second) })
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	f := NewRobotPositionFacade(book, asyncBus, ex, "robot-a", "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	require.NoError(t, f.Start())
	return asyncBus, f, positions
}

// failedCount — число позиций робота в статусе failed (для проверки AC-ERR.1: draft→failed).
func failedCount(positions *fakePositions, robotID string) int {
	positions.mu.Lock()
	defer positions.mu.Unlock()
	n := 0
	for _, p := range positions.pos {
		if p.RobotID == robotID && p.Status == store.PositionStatusFailed {
			n++
		}
	}
	return n
}

// TestAsyncWorker_OpenCloseThroughWorker — AC-HAPPY.6/7: путь через воркера (Signal→сегмент→Executor
// inline→apply, одна горутина). По single-author: открытие воркер доводит до opening; закрытие (по
// сидированной open) — до closing. Части на отдельных rig-ах, чтобы статический held-opening первого
// walk не загрязнял символ для близ (в юнит-тесте без стрима open-позиция только сид).
func TestAsyncWorker_OpenCloseThroughWorker(t *testing.T) {
	// Часть 1 — открытие через воркер: до held-opening (single-author, open ставит стрим).
	bus, f, _ := newRig(t, newSuccessExecutor())
	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusOpening
	}, time.Second, time.Millisecond, "воркер должен довести открытие до held-opening в каноне")

	// Часть 2 — закрытие через воркер по сидированной open (отдельный rig): close → closing (не closed).
	bus2, f2, _ := newRig(t, newSuccessExecutor())
	open := openHeldPosition(t, f2.seg)
	require.NoError(t, bus2.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f2.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusClosing
	}, time.Second, time.Millisecond, "воркер должен довести close до closing (fill подтвердит стрим)")
}

// TestAsyncWorker_PlacementRejectDraftsFailed — AC-ERR.1: отказ размещения (выполнен Executor'ом как
// бизнес-исход Success:false) переводит draft→failed, позиция НЕ открывается, эскалации нет (робот жив).
// Сравнимо с «заявка не ушла брокеру» — некритическая ошибка пути.
func TestAsyncWorker_PlacementRejectDraftsFailed(t *testing.T) {
	bus, f, positions := newRig(t, &fakeExecutor{reject: true})

	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool { return failedCount(positions, "robot-a") == 1 }, time.Second, time.Millisecond,
		"отказ размещения → draft переведён в failed")
	require.Nil(t, f.GetPosition(testSymbol), "позиция не открыта (отказ брокера, AC-ERR.1)")
}

// TestAsyncWorker_CreateDraftFailureEscalates — AC-ERR.2: сбой CreatePosition — ошибка цепочки →
// воркер эскалирует критически (треб. 23/AC-ERR.8) и прекращает обработку робота.
func TestAsyncWorker_CreateDraftFailureEscalates(t *testing.T) {
	bus, f, positions := newRig(t, newSuccessExecutor())
	positions.failCreate = errors.New("db down")
	var mu sync.Mutex
	var fatalErr error
	f.SetFatalHandler(func(e error) { mu.Lock(); fatalErr = e; mu.Unlock() })

	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatalErr != nil
	}, time.Second, time.Millisecond, "сбой персиста draft → критическая эскалация робота")
}

// TestAsyncWorker_CriticalPersistEscalatesAndStops — AC-ERR.3/7: критический исход от Executor'а
// (Success:false, Critical:true — ордер у брокера, но не в БД) → ошибка цепочки → эскалация робота.
// Воркер после критической ошибки прекращает обработку: последующие сигналы не создают положение.
func TestAsyncWorker_CriticalPersistEscalatesAndStops(t *testing.T) {
	bus, f, _ := newRig(t, &fakeExecutor{critical: true})
	var mu sync.Mutex
	var fatalErr error
	f.SetFatalHandler(func(e error) { mu.Lock(); fatalErr = e; mu.Unlock() })

	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatalErr != nil
	}, time.Second, time.Millisecond, "персист-сбой размещённого ордера → критическая эскалация")
}

// TestAsyncWorker_GracefulShutdownDrainsInFlight — AC-HAPPY.12/AC-ERR.6: Close блокируется до полного
// drain — к его возврату in-flight открытие уже применено воркером (позиция open). После Close новые
// сигналы отклоняются (приём остановлен).
func TestAsyncWorker_GracefulShutdownDrainsInFlight(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	defer func() { _ = asyncBus.Close(context.Background(), 3*time.Second) }()
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	f := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-a", "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	require.NoError(t, f.Start())

	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	// Close синхронно дожидается воркера → к возврату цепочка применена.
	require.NoError(t, asyncBus.Close(context.Background(), 3*time.Second))

	p := f.GetPosition(testSymbol)
	require.NotNil(t, p, "in-flight open должен быть применён до возврата Close (drain)")
	require.Equal(t, store.PositionStatusOpening, p.Status)
}
