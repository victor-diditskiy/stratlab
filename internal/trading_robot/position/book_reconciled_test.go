// book_reconciled_test.go — t-32, фаза 5: гейт reconciled (Раздел 3), лёгкая загрузка LoadHeld (task-5.1)
// и восстановление opening-ветки (task-5.3). Соответствие AC-HAPPY-RESTORE / AC-EDGE-RESTORE.
package position

import (
	"context"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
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

	// held-позиции в каноне (heldOfLocked видит открытую).
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status)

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
		ID: "p-openflag", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpening, Side: "BUY",
	}
	fo := newFakeOrders()
	if hasOrder {
		o := brokerOrderSide("robot-1", "p-openflag", "o-open", status, "BUY", time.Now().UTC())
		o.FilledQuantity = filled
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
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-open", Success: true}))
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
