// book_reconciled_test.go — t-32, фаза 5: гейт reconciled (Раздел 3), лёгкая загрузка LoadHeld (task-5.1)
// и восстановление opening-ветки (task-5.3). Соответствие AC-HAPPY-RESTORE / AC-EDGE-RESTORE.
package position

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// ——— Гейт reconciled (task-5.2) ———

// seedHeldOpenUnreconciled кладёт open-позицию в БД и канон сегмента БЕЗ снятия гейта reconciled
// (свежий сегмент/не сходившаяся): held → гейт закрыт (AC-EDGE-RESTORE.1/9).
func seedHeldOpenUnreconciled(t *testing.T, seg *bookSegment) *store.FinamPosition {
	t.Helper()
	ctx := context.Background()
	p := &store.FinamPosition{RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusOpen, Exchange: "finam", OpenedAt: time.Now().UTC()}
	require.NoError(t, seg.book.positions.CreatePosition(ctx, p))
	fresh, err := seg.book.positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	seg.addOpen(fresh)
	return fresh
}

// TestBook_ReconciledGateBlocksOpenAndClose — AC-EDGE-RESTORE.9: единый guard блокирует И open, И close
// на несведённом символе с held-позицией; частные гейты — после. Сходимость снимает гейт.
func TestBook_ReconciledGateBlocksOpenAndClose(t *testing.T) {
	seg, _ := newTestBook()
	open := seedHeldOpenUnreconciled(t, seg)

	// open блокируется not_reconciled (ДО duplicate_open).
	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "not_reconciled", oc.Reason)

	// close блокируется not_reconciled (ДО no_position) — гейт общий для обоих путей размещения.
	_, oc, err = seg.HandleStrategySignal(context.Background(), closeSig(uuid.New(), open.ID))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "not_reconciled", oc.Reason)

	// Сходимость (AC-EDGE-RESTORE.1) снимает гейт: после markReconciled close размещается (частный гейт no_position/…).
	seg.markReconciled(testSymbol)
	_, oc, err = seg.HandleStrategySignal(context.Background(), closeSig(uuid.New(), open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published, "после сходимости закрытие размещается (гейт снят)")
}

// TestBook_ReconciledEmptyInventoryImmediately — AC-HAPPY-RESTORE.2: нет held и нет draft/pendingPos →
// символ сведён сразу, новое открытие НЕ ждёт событие стрима.
func TestBook_ReconciledEmptyInventoryImmediately(t *testing.T) {
	seg, _ := newTestBook()
	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Published, "пустой активный инвентарь → открытие размещается сразу")
}

// TestBook_ReconciledResetRearmsAndRobotRestartKeeps — AC-EDGE-RESTORE.2/.3:
// resetReconciled (потеря стрима/ре-арм) снова закрывает гейт held-символа; повторная сходимость (рестарт
// процесса → заново сведён) снова открывает. Используем open-сигналы (не оставляют in-flight pending):
// при открытом гейте с held-позицией open отклоняется ЧАСТНЫМ duplicate_open, при закрытом — not_reconciled.
func TestBook_ReconciledResetRearmsAndRobotRestartKeeps(t *testing.T) {
	seg, _ := newTestBook()
	seedHeldOpenUnreconciled(t, seg)
	seg.markReconciled(testSymbol)

	// Сведён + held → open отклоняется частным гейтом duplicate_open (НЕ not_reconciled): гейт открыт.
	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "duplicate_open", oc.Reason)

	// AC-EDGE-RESTORE.3: потеря стрима (resetReconciled) → гейт снова закрыт.
	seg.resetReconciled()
	_, oc, err = seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "not_reconciled", oc.Reason)

	// AC-EDGE-RESTORE.2: повторная сходимость (ре-арм) снова открывает гейт.
	seg.markReconciled(testSymbol)
	_, oc, err = seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "duplicate_open", oc.Reason)
}

// TestBook_ResetAllGatesRearmsAllSegments — process-wide потеря стрима заявок (ResetAllGates) ре-армит
// гейты reconciled ВСЕХ сегментов (всех роботов счёта), а не одного. Потребитель заявок — PositionBook,
// поэтому onLost счёта закрывает гейты всех роботов до повторной GetOrders-сходимости.
func TestBook_ResetAllGatesRearmsAllSegments(t *testing.T) {
	seg1, _ := newTestBook()
	book := seg1.book

	// Два робота одного счёта, оба сведены (гейты открыты) по held-символу.
	seg2 := book.Segment("robot-2")
	seedHeldOpenUnreconciled(t, seg1)
	seedHeldOpenUnreconciled(t, seg2)
	seg1.markReconciled(testSymbol)
	seg2.markReconciled(testSymbol)

	// До ре-арма: гейт открыт → open отклоняется ЧАСТНЫМ duplicate_open (не not_reconciled) у обоих.
	_, oc1, err := seg1.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.Equal(t, "duplicate_open", oc1.Reason)
	_, oc2, err := seg2.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.Equal(t, "duplicate_open", oc2.Reason)

	// Process-wide потеря → ResetAllGates закрывает гейты ВСЕХ роботов.
	book.ResetAllGates()

	_, oc1, err = seg1.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.Equal(t, "not_reconciled", oc1.Reason, "гейт robot-1 ре-армлен")
	_, oc2, err = seg2.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.Equal(t, "not_reconciled", oc2.Reason, "гейт robot-2 ре-армлен")
}

// ——— Лёгкая загрузка LoadHeld (task-5.1) ———

// TestLoadHeld_NoGetOrders — AC-HAPPY-RESTORE.1: LoadHeld НЕ вызывает GetOrders (старт не блокируется
// брокером); held (open/closing/opening) и draft ложатся в сегмент.
func TestLoadHeld_NoGetOrders(t *testing.T) {
	positions := newFakePositions()
	positions.pos["p-open"] = &store.FinamPosition{ID: "p-open", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY"}
	positions.pos["p-close"] = &store.FinamPosition{ID: "p-close", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusClosing, Side: "BUY"}
	positions.pos["p-open2"] = &store.FinamPosition{ID: "p-open2", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpening, Side: "BUY"}
	positions.pos["p-draft"] = &store.FinamPosition{ID: "p-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY"}
	fo := newFakeOrders() // GetOrders НЕ должен вызываться
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.LoadHeld(context.Background(), testSymbol))

	// Все held-позиции загружены в канон. GetPosition здесь не подходит для проверки конкретного
	// статуса: тест намеренно нарушает production-инвариант ≤1 held на symbol, а порядок map не задан.
	seg.segMu.Lock()
	require.Equal(t, store.PositionStatusOpen, seg.byPos["p-open"].Status)
	require.Equal(t, store.PositionStatusClosing, seg.byPos["p-close"].Status)
	require.Equal(t, store.PositionStatusOpening, seg.byPos["p-open2"].Status)
	seg.segMu.Unlock()

	// draft → pendingPos (блок открытия); GetOrders не вызывался.
	seg.segMu.Lock()
	_, hasPending := seg.pendingPos[testSymbol]
	seg.segMu.Unlock()
	require.True(t, hasPending, "draft блокирует новое открытие (pendingPos)")
	fo.mu.Lock()
	calls := fo.calls
	fo.mu.Unlock()
	require.Zero(t, calls, "LoadHeld не вызывает GetOrders (AC-HAPPY-RESTORE.1)")

	// Восстановленный draft (pendingPos) + не сведённый символ → открытие блокируется гейтом not_reconciled.
	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "not_reconciled", oc.Reason)
}

// ——— Восстановление opening-ветки (task-5.3) ———

// restoreOpeningFixture строит книгу с одной opening-позицией (side BUY) и заданным открывающим ордером.
func restoreOpeningFixture(t *testing.T, status orders.OrderStatus, filled int64, hasOrder bool) (*bookSegment, *fakePositions) {
	t.Helper()
	positions := newFakePositions()
	positions.pos["p-openflag"] = &store.FinamPosition{
		ID: "p-openflag", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpening, Side: "BUY",
	}
	fo := newFakeOrders()
	if hasOrder {
		o := brokerOrderSide("robot-1", "p-openflag", "o-open", status, "BUY", time.Now().UTC())
		o.FilledQuantity = observedFillInt(filled)
		fo.orders = []BrokerOrder{o}
	}
	lo := newFakeLocalOrders()
	lo.addOrder("p-openflag", "o-open", "BUY") // локальная заявка для write-through fill
	seg := newTestBookFull(positions, lo, fo)
	return seg, positions
}

// TestRestoreOpening_FilledToOpen — AC-HAPPY-RESTORE.4: открывающий FILLED → opening→open.
func TestRestoreOpening_FilledToOpen(t *testing.T) {
	seg, _ := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_FILLED, 10, true)
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status, "FILLED → open (AC-HAPPY-RESTORE.4)")
}

// TestRestoreOpening_ActiveStaysOpening — AC-HAPPY-RESTORE.5: NEW (fill=0) → остаётся opening held, без повторного размещения.
func TestRestoreOpening_ActiveStaysOpening(t *testing.T) {
	seg, _ := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_NEW, 0, true)
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpening, p.Status, "NEW → остаётся opening (AC-HAPPY-RESTORE.5)")
}

// TestRestoreOpening_SettledPartialToOpen — AC-HAPPY-RESTORE.6: PARTIALLY_FILLED с fill>0 → open с фактич. fill.
func TestRestoreOpening_SettledPartialToOpen(t *testing.T) {
	seg, positions := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED, 4, true)
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status, "PARTIALLY_FILLED fill>0 → open (AC-HAPPY-RESTORE.6)")
	// write-through фактического fill открывающего: остаток закрытия вычислим из заявок.
	stored := positions.get("p-openflag")
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusOpen, stored.Status)
}

// TestRestoreOpening_TerminalFails — AC-EDGE-RESTORE.7: терминальная неисполненная (fill=0) → failed + ошибка.
func TestRestoreOpening_TerminalFails(t *testing.T) {
	seg, _ := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_CANCELED, 0, true)
	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "терминальная неисполненная открывающая → критическая ошибка (AC-EDGE-RESTORE.7)")
	stored := seg.book.positions
	p, perr := stored.GetPositionByID(context.Background(), "p-openflag")
	require.NoError(t, perr)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusFailed, p.Status)
}

// TestRestoreOpening_NoOrderFails — AC-EDGE-RESTORE.7: открывающей вовсе НЕТ (ни брокерской, ни локальной) → failed + ошибка.
func TestRestoreOpening_NoOrderFails(t *testing.T) {
	seg, _ := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_UNSPECIFIED, 0, false)
	// t-43 (T-2): локальная заявка тоже участвует в атрибуции; для сценария «открывающей нет вовсе» убираем и её.
	seg.book.localOrders.(*fakeLocalOrders).orders = map[string][]*store.FinamOrder{}
	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err)
	p, perr := seg.book.positions.GetPositionByID(context.Background(), "p-openflag")
	require.NoError(t, perr)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusFailed, p.Status)
}

// TestRestoreOpening_LocalOrderFallbackTrusted — t-43 (T-2, AC-EDGE.3): opening-позиция с ЛОКАЛЬНОЙ открывающей
// заявкой (брокерский срез пуст/метка недоступна) НЕ фейлится молча: заявка атрибутируется по position_id,
// позиция остаётся opening (held-блок, повторного размещения нет).
func TestRestoreOpening_LocalOrderFallbackTrusted(t *testing.T) {
	seg, positions := restoreOpeningFixture(t, orders.OrderStatus_ORDER_STATUS_UNSPECIFIED, 0, false)
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol),
		"opening с локальной активной открывающей заявкой восстанавливается без критической ошибки")
	p, perr := positions.GetPositionByID(context.Background(), "p-openflag")
	require.NoError(t, perr)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpening, p.Status, "локальная активная открывающая заявка → opening held, не failed")
}

// TestApplyOrderState_MarksReconciled — событие стрима по метке робота снимает гейт reconciled
// (AC-EDGE-RESTORE.1); ApplyOrderState для opening + PARTIALLY_FILLED fill>0 открывает позицию (AC-HAPPY-RESTORE.6).
func TestApplyOrderState_MarksReconciled(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	// Held-opening НЕ сведён: open-сигнал блокируется не гейтом не not_reconciled.
	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-open", OrderRef: testOrderRef("o-open"), Success: true}))
	require.Equal(t, store.PositionStatusOpening, seg.GetPosition(testSymbol).Status)
	require.False(t, seg.reconciled[testSymbol], "после воркерского пути символ ещё не сведён")

	// Стрим: PARTIALLY_FILLED fill>0 открывающей заявки → opening→open + снятие гейта.
	pid := seg.GetPosition(testSymbol).ID
	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(pid, "BUY", orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED, 5)))

	require.Equal(t, store.PositionStatusOpen, seg.GetPosition(testSymbol).Status, "частичный fill → open (AC-HAPPY-RESTORE.6)")
	seg.segMu.Lock()
	rec := seg.reconciled[testSymbol]
	seg.segMu.Unlock()
	require.True(t, rec, "событие стрима снимает гейт reconciled (AC-EDGE-RESTORE.1)")
}

// TestReconcileFromOrders_ApplyFailureKeepsGateClosed — успешный GetOrders ещё не доказывает
// сходимость: если применение snapshot не прошло, reconciled остаётся false.
func TestReconcileFromOrders_ApplyFailureKeepsGateClosed(t *testing.T) {
	positions := newFakePositions()
	fo := newFakeOrders()
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)
	fresh := createPosition(t, positions, seg, store.PositionStatusOpening)
	seedHeld(seg, fresh)
	fo.orders = []BrokerOrder{brokerOrder("robot-1", fresh.ID, "o-1", orders.OrderStatus_ORDER_STATUS_FILLED)}
	positions.failMarkOpen = errors.New("mark open failed")

	err := seg.book.ReconcileFromOrders(context.Background(), "acc-1")
	require.Error(t, err)

	seg.segMu.Lock()
	reconciled := seg.reconciled[testSymbol]
	seg.segMu.Unlock()
	require.False(t, reconciled, "ошибка применения snapshot не должна снимать reconciled-гейт")
}

func TestReconcileFromOrders_KeepsOnlyIncompletePositionGated(t *testing.T) {
	positions := newFakePositions()
	localOrders := newFakeLocalOrders()
	book := NewPositionBook("account-1", positions, localOrders, newFakeOrders(), testRisk(), nil, zap.NewNop())
	segA, segB := book.Segment("robot-a"), book.Segment("robot-b")
	segA.SetRunID("run-a")
	segB.SetRunID("run-b")
	positionA := &store.FinamPosition{RobotID: "robot-a", Symbol: "CRU6@RTSX", Side: "BUY", Status: store.PositionStatusOpen}
	positionB := &store.FinamPosition{RobotID: "robot-b", Symbol: "SiU6@RTSX", Side: "BUY", Status: store.PositionStatusOpen}
	require.NoError(t, positions.CreatePosition(context.Background(), positionA))
	require.NoError(t, positions.CreatePosition(context.Background(), positionB))
	segA.addOpen(positionA)
	segB.addOpen(positionB)
	segA.resetReconciled()
	segB.resetReconciled()
	localOrders.legacy[positionA.ID] = types.ErrLegacyIdentityUnresolved

	require.NoError(t, book.ReconcileFromOrders(context.Background(), "account-1"))
	require.False(t, segA.reconciled[positionA.Symbol], "incomplete source identity keeps only position A gated")
	require.True(t, segB.reconciled[positionB.Symbol], "independent complete position B is reconciled")
}

// Эти воспроизводители фиксируют три независимых обхода FVER-006 до исправления.
func TestT63R11CompletenessBaseline(t *testing.T) {
	t.Run("terminal_event_keeps_active_unknown_gated", func(t *testing.T) {
		db, dsn := t63R11PositionDB(t)
		robot, active, closed := uuid.NewString(), uuid.NewString(), uuid.NewString()
		_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status) VALUES($1,'gate-r11','test','X','test','stopped')`, robot)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange,profit,open_order_id) VALUES($1,$3,'X','BUY','open','test',777,'unknown-X'),($2,$3,'X','BUY','closed','test',888,'closed-O')`, active, closed, robot)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO finam_orders(order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity) VALUES('unknown-X',NULL,$1,$2,'BUY','X',2,1.25),('closed-O','closed-E',$1,$3,'BUY','X',2,2)`, robot, active, closed)
		require.NoError(t, err)
		t63R11PositionMigrate(t, dsn, "20261002000001")
		book, reader := t63R11Book(t, dsn)
		seg := book.Segment(robot)
		require.NoError(t, seg.LoadHeld(context.Background(), "X"))
		snapshot := t63R11PositionSource(t, reader)
		require.False(t, seg.reconciled["X"])
		require.NoError(t, book.ApplyOrderState(context.Background(), events.OrderStateEvent{AccountID: "1993176", OrderID: "closed-O", ExecID: "closed-E", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(2)}))
		require.False(t, seg.reconciled["X"], "terminal C не подтверждает completeness активной A")
		require.Equal(t, snapshot, t63R11PositionSource(t, reader))
	})
	t.Run("reset_during_check", func(t *testing.T) {
		seg, _ := newTestBook()
		p := seedHeldOpenUnreconciled(t, seg)
		entered, release := make(chan struct{}), make(chan struct{})
		wrapped := &t63R11BlockingCompleteness{localOrders: seg.book.localOrders, entered: entered, release: release}
		seg.book.localOrders = wrapped
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- seg.book.markReconciledIfComplete(ctx, seg, p.Symbol) }()
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("completeness check не достигнут")
		}
		seg.book.ResetGate(seg.robotID)
		close(release)
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-ctx.Done():
			t.Fatal("check не завершился")
		}
		require.False(t, seg.reconciled[p.Symbol], "результат проверки до stream-loss reset не открывает gate")
	})
	t.Run("recalc_unknown_preserves_metrics", func(t *testing.T) {
		positions, local, trades := newFakePositions(), newFakeLocalOrders(), newFakeTrades()
		book := NewPositionBook("account-1", positions, local, newFakeOrders(), testRisk(), nil, zap.NewNop())
		book.trades = trades
		p := seedClosedPosition(t, positions, local, 1, 1)
		value := 777.0
		require.NoError(t, positions.UpdatePositionMetrics(context.Background(), p.ID, store.PositionMetrics{Profit: &value}))
		before, err := positions.GetPositionByID(context.Background(), p.ID)
		require.NoError(t, err)
		require.Equal(t, &value, before.Profit)
		local.legacy[p.ID] = types.ErrLegacyIdentityUnresolved
		_, err = book.Segment(p.RobotID).recalcPosition(context.Background(), p.ID, true)
		require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
		got, err := positions.GetPositionByID(context.Background(), p.ID)
		require.NoError(t, err)
		require.Equal(t, &value, got.Profit)
	})
}

type t63R11BlockingCompleteness struct {
	localOrders
	entered chan struct{}
	release chan struct{}
}

func (s *t63R11BlockingCompleteness) CheckLegacyPosition(ctx context.Context, position string) error {
	close(s.entered)
	select {
	case <-s.release:
		return s.localOrders.CheckLegacyPosition(ctx, position)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestT63R12GateInvalidation(t *testing.T) {
	for _, tc := range []struct {
		name         string
		all, initial bool
	}{
		{"reset_gate_initial_false", false, false}, {"reset_gate_initial_true", false, true},
		{"reset_all_initial_false", true, false}, {"reset_all_initial_true", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seg, _ := newTestBook()
			p := seedHeldOpenUnreconciled(t, seg)
			if tc.initial {
				require.NoError(t, seg.book.markReconciledIfComplete(context.Background(), seg, p.Symbol))
			}
			require.Equal(t, tc.initial, t63R12Gate(seg, p.Symbol))
			ctx, finish := t63R12BeginCheck(t, seg, p.Symbol)
			resetDone := make(chan struct{})
			go func() {
				if tc.all {
					seg.book.ResetAllGates()
				} else {
					seg.book.ResetGate(seg.robotID)
				}
				close(resetDone)
			}()
			select {
			case <-resetDone:
			case <-ctx.Done():
				t.Fatal("reset удерживает SQL check")
			}
			require.False(t, t63R12Gate(seg, p.Symbol))
			finish()
			require.False(t, t63R12Gate(seg, p.Symbol))
		})
	}
	t.Run("inventory_changed", func(t *testing.T) {
		seg, _ := newTestBook()
		p := seedHeldOpenUnreconciled(t, seg)
		_, finish := t63R12BeginCheck(t, seg, p.Symbol)
		other := *p
		other.ID = uuid.NewString()
		seg.segMu.Lock()
		delete(seg.byPos, p.ID)
		seg.byPos[other.ID] = &other
		seg.bySymbol[p.Symbol] = []*store.FinamPosition{&other}
		seg.segMu.Unlock()
		finish()
		require.False(t, t63R12Gate(seg, p.Symbol))
	})
	t.Run("multiple_active_ids", func(t *testing.T) {
		seg, _ := newTestBook()
		p := seedHeldOpenUnreconciled(t, seg)
		other := *p
		other.ID = uuid.NewString()
		seg.addOpen(&other)
		seen := map[string]bool{}
		seg.book.localOrders = &t63R12Check{localOrders: seg.book.localOrders, check: func(_ context.Context, id string) error { seen[id] = true; return nil }}
		require.NoError(t, seg.book.markReconciledIfComplete(context.Background(), seg, p.Symbol))
		require.Equal(t, map[string]bool{p.ID: true, other.ID: true}, seen)
		seg.resetReconciled()
		seg.book.localOrders = &t63R12Check{localOrders: seg.book.localOrders, check: func(_ context.Context, id string) error {
			if id == other.ID {
				return types.ErrLegacyIdentityUnresolved
			}
			return nil
		}}
		require.NoError(t, seg.book.markReconciledIfComplete(context.Background(), seg, p.Symbol))
		require.False(t, t63R12Gate(seg, p.Symbol))
	})
	for _, name := range []string{"independent_robot", "independent_symbol", "next_reconcile_after_reset"} {
		t.Run(name, func(t *testing.T) {
			seg, _ := newTestBook()
			p := seedHeldOpenUnreconciled(t, seg)
			ctx, finish := t63R12BeginCheck(t, seg, p.Symbol)
			if name == "next_reconcile_after_reset" {
				seg.book.ResetGate(seg.robotID)
				finish()
				require.False(t, t63R12Gate(seg, p.Symbol))
				require.NoError(t, seg.book.markReconciledIfComplete(ctx, seg, p.Symbol))
				require.True(t, t63R12Gate(seg, p.Symbol))
				return
			}
			otherSeg := seg
			other := *p
			other.ID = uuid.NewString()
			if name == "independent_robot" {
				otherSeg = seg.book.Segment("other-robot")
				other.RobotID = otherSeg.robotID
			} else {
				other.Symbol = "other-symbol"
			}
			otherSeg.addOpen(&other)
			require.NoError(t, seg.book.markReconciledIfComplete(ctx, otherSeg, other.Symbol))
			require.True(t, t63R12Gate(otherSeg, other.Symbol))
			seg.book.ResetGate(seg.robotID)
			finish()
			require.False(t, t63R12Gate(seg, p.Symbol))
			if name == "independent_robot" {
				require.True(t, t63R12Gate(otherSeg, other.Symbol))
			}
		})
	}
}

func TestT63R11Completeness(t *testing.T) {
	t.Run("AC_REC_008", func(t *testing.T) {
		for _, refsOnly := range []bool{false, true} {
			name := "source"
			if refsOnly {
				name = "refs_only"
			}
			t.Run(name, func(t *testing.T) {
				dsn, robot, a, b, _ := t63R12LegacyFixture(t, "unknown-X", refsOnly)
				ctx := context.Background()
				for restart := 0; restart < 2; restart++ {
					book, db := t63R11Book(t, dsn)
					seg := book.Segment(robot)
					before := t63R11PositionSource(t, db)
					require.ErrorIs(t, book.localOrders.CheckLegacyPosition(ctx, a), types.ErrLegacyIdentityUnresolved)
					require.NoError(t, book.localOrders.CheckLegacyPosition(ctx, b), "закрытая unrelated unknown не блокирует B")
					require.NoError(t, seg.LoadHeld(ctx, "X"))
					require.NoError(t, seg.LoadHeld(ctx, "B"))
					require.ErrorIs(t, book.ReconcileSymbol(ctx, robot, "1993176", "X"), types.ErrLegacyIdentityUnresolved)
					require.NoError(t, book.ReconcileSymbol(ctx, robot, "1993176", "B"))
					for snapshot := 0; snapshot < 2; snapshot++ {
						require.NoError(t, book.ReconcileFromOrders(ctx, "1993176"))
						require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: "C-O", ExecID: "C-E", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(2)}))
						require.False(t, t63R12Gate(seg, "X"))
						require.True(t, t63R12Gate(seg, "B"))
						ex := newSuccessExecutor()
						fm := &fakeMetrics{}
						f := NewRobotPositionFacade(book, nil, ex, robot, robot, "1993176", zap.NewNop())
						f.SetMetricsRecorder(fm)
						require.NoError(t, f.onStrategySignal(ctx, robotOpenSignal(robot, "X", uuid.New())))
						require.NoError(t, f.onStrategySignal(ctx, robotCloseSignal(robot, a, "X", uuid.New())))
						require.Zero(t, execCalls(ex))
						require.Len(t, fm.rej(), 2)
						for _, r := range fm.rej() {
							require.Equal(t, "not_reconciled", r.reason)
						}
						_, out, err := seg.HandleStrategySignal(ctx, robotOpenSignal(robot, "B", uuid.New()))
						require.NoError(t, err)
						require.Equal(t, "duplicate_open", out.Reason)
						require.Equal(t, b, seg.GetPosition("B").ID)
						require.Equal(t, before, t63R11PositionSource(t, db))
					}
				}
			})
		}
	})
	t.Run("AC_ERR_014", func(t *testing.T) { t63R12UnknownEffects(t) })
}
