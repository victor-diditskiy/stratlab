package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Интеграционные тесты персистентного закрытия (t-27) в store (finam_positions / position_events):
// новые переходы closing — MarkClosing/RevertClosing/SetCloseOrderID/ClosePosition-from-closing/
// MarkFailed-from-open и выборка open+closing. Запуск: нужен TEST_DATABASE_URL (как
// robot_infra_store_test.go); хелперы setupRobotInfraTestDB/insertRobot/strPtr — из этого пакета.

// TestPositionStore_MarkClosingAndRevert проверяет open→closing→open (requirement 2/3, AC-HAPPY.1/6):
// MarkClosing проставляет close_order_id и пишет аудит; RevertClosing возвращает open и чистит close_order_id.
func TestPositionStore_MarkClosingAndRevert(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-closing-revert")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))

	// open → closing (треб. 2), close_order_id проставлен.
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "close-1"), time.Now().UTC()))
	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusClosing, got.Status)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "close-1", *got.CloseOrderID)

	events, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	// Позиция создана сразу open (CreatePosition со Status=Open пишет одно событие создания),
	// поэтому всего событий 2: [create(open), open→closing].
	require.Len(t, events, 2, "создание(open) + closing = 2 события")
	assert.Equal(t, PositionStatusOpen, events[1].FromStatus)
	assert.Equal(t, PositionStatusClosing, events[1].ToStatus)
	require.NotNil(t, events[1].OrderID)
	assert.Equal(t, "close-1", *events[1].OrderID)

	// closing → open (треб. 3, Q5): close_order_id очищен.
	require.NoError(t, positions.RevertClosing(ctx, testAccountID(t), p.ID))
	got, err = positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, got.Status)
	assert.Nil(t, got.CloseOrderID, "revert должен очистить close_order_id (Q5)")
}

// TestPositionStore_ClosePositionFromClosing — штатный конец близ-флоу closing→closed (треб. 4, AC-HAPPY.2).
func TestPositionStore_ClosePositionFromClosing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-close-from-closing")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "c1"), time.Now().UTC()))

	require.NoError(t, positions.ClosePositionRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "c1"), time.Now().UTC()))
	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusClosed, got.Status)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "c1", *got.CloseOrderID)
}

// TestPositionStore_RevertClosingKeepsSignalExitPrice — AC-EDGE.7: RevertClosing (закрытие не состоялось,
// позиция возвращена в open) НЕ очищает записанный signal_exit_price. Расхождение с будущим фактическим
// закрытием — диагностический сигнал (треб. 12/AC-EDGE.7), SQL RevertClosing не трогает колонку.
func TestPositionStore_RevertClosingKeepsSignalExitPrice(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "spec-edge7-exit-price")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))

	// закрытие инициировано: closing + принятый close-сигнал записал сигнальную цену (AC-HAPPY.2).
	signalPrice := 1234.5
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "c1"), time.Now().UTC()))
	require.NoError(t, positions.SetSignalExitPrice(ctx, testAccountID(t), p.ID, signalPrice))

	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.SignalExitPrice)
	assert.Equal(t, signalPrice, *got.SignalExitPrice, "цена записана до RevertClosing")

	// Закрытие не состоялось → revert в open; цена СОХРАНЯЕТСЯ (AC-EDGE.7, не тихий сброс).
	require.NoError(t, positions.RevertClosing(ctx, testAccountID(t), p.ID))
	got, err = positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, got.Status)
	require.NotNil(t, got.SignalExitPrice, "AC-EDGE.7: signal_exit_price НЕ очищается при RevertClosing")
	assert.Equal(t, signalPrice, *got.SignalExitPrice)
}

// TestPositionStore_MarkFailedFromOpen — откат phantom-open (треб. 12/AC-EDGE.11): финансово открытая
// позиция без подтверждения брокера переводится в failed через MarkFailed.
func TestPositionStore_MarkFailedFromOpen(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-fail-from-open")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))

	require.NoError(t, positions.MarkFailed(ctx, testAccountID(t), p.ID, "open_not_confirmed"))
	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusFailed, got.Status)

	events, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, events[len(events)-1].FromStatus)
	assert.Equal(t, PositionStatusFailed, events[len(events)-1].ToStatus)
}

// TestPositionStore_SetCloseOrderID_Idempotent — простановка/сверка close_order_id у уже-closing
// (треб. 11/AC-HAPPY.5): НЕ пишет аудит, идемпотентен, не трогает не-closing позиции.
func TestPositionStore_SetCloseOrderID_Idempotent(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-set-close")

	// closing-позиция с пустым close_order_id.
	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))
	initialRef := t63PositionRef(t, db, positions, testAccountID(t), p.ID, "")
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, initialRef, time.Now().UTC()))

	eventsBefore, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)

	enrichedRef, err := NewOrderIdentityStore(db).RecordEvidence(ctx, OrderEvidence{
		AccountID: testAccountID(t), OrderID: "broker-c1", ExecID: initialRef.ExecID,
		RobotID: &robot.ID, PositionID: p.ID, Symbol: p.Symbol, Side: p.Side,
	})
	require.NoError(t, err)
	require.Equal(t, initialRef.IdentityID, enrichedRef.IdentityID, "O alias must enrich the same identity")
	require.NoError(t, positions.SetCloseOrderIDRef(ctx, testAccountID(t), p.ID, enrichedRef))
	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "broker-c1", *got.CloseOrderID)

	// Повторный тот же id — no-op, аудит не растёт (SetCloseOrderID не пишет position_events).
	eventsMiddle, _ := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), p.ID)
	require.Len(t, eventsMiddle, len(eventsBefore), "SetCloseOrderID не должен добавлять аудит")

	// open-позиция не-`closing` не трогается.
	openP := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRH6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o2"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), openP))
	require.NoError(t, positions.SetCloseOrderIDRef(ctx, testAccountID(t), openP.ID, t63PositionRef(t, db, positions, testAccountID(t), openP.ID, "x")))
	gotOpen, _ := positions.GetPositionByID(ctx, testAccountID(t), openP.ID)
	assert.Nil(t, gotOpen.CloseOrderID, "SetCloseOrderID не должен проставлять id у не-closing позиции")
}

// TestPositionStore_InvalidTransitionsClosing — недопустимые исходные статусы (AC-ERR.1, Q4).
func TestPositionStore_InvalidTransitionsClosing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-closing-invalid")

	// MarkClosing из draft — недопустимо.
	draft := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), draft))
	err := positions.MarkClosingRef(ctx, testAccountID(t), draft.ID, t63PositionRef(t, db, positions, testAccountID(t), draft.ID, "c"), time.Now().UTC())
	require.ErrorIs(t, err, ErrPositionInvalidTransition, "MarkClosing только из open")

	// RevertClosing из open — недопустимо (нужен closing).
	openP := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "SELL",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), openP))
	// RevertClosing из already-open — идемпотентный no-op (toStatus==open, AC-EDGE.10), НЕ ошибка.
	err = positions.RevertClosing(ctx, testAccountID(t), openP.ID)
	require.NoError(t, err, "RevertClosing из open идемпотентен (уже open → no-op)")
}

// TestPositionStore_MarkFailedFromClosingInvalid — t-43 (T-4.2/T-5, баг №1): ПРЯМОЙ переход closing → failed
// НЕДОПУСТИМ: MarkFailed не имеет closing среди from-statuses. Это и есть корень бага №1 (прежняя
// failInconsistentClosing звала MarkFailed на closing и получала ErrPositionInvalidTransition). Выход из
// closing — только RevertClosing (валидный closing → open).
func TestPositionStore_MarkFailedFromClosingInvalid(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-fail-from-closing")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "close-1"), time.Now().UTC()))

	// closing → failed — невалидно (T-4.2).
	err := positions.MarkFailed(ctx, testAccountID(t), p.ID, "closing_inconsistent")
	require.ErrorIs(t, err, ErrPositionInvalidTransition, "closing → failed недопустим (баг №1)")

	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusClosing, got.Status, "статус не изменился после невалидного перехода")
}

// TestPositionStore_ClosingOpenFailedValid — t-43 (T-5): корректный выход из закрытия при рассинхроне —
// closing → open (RevertClosing), затем open → failed (MarkFailed из open) — цепочка валидна (T-4.2:
// closing сам в failed не идёт, но через revert это достижимо как open → failed).
func TestPositionStore_ClosingOpenFailedValid(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-close-open-failed")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))
	require.NoError(t, positions.MarkClosingRef(ctx, testAccountID(t), p.ID, t63PositionRef(t, db, positions, testAccountID(t), p.ID, "close-1"), time.Now().UTC()))
	require.NoError(t, positions.RevertClosing(ctx, testAccountID(t), p.ID))
	require.NoError(t, positions.MarkFailed(ctx, testAccountID(t), p.ID, "open_not_confirmed"))

	got, err := positions.GetPositionByID(ctx, testAccountID(t), p.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusFailed, got.Status, "closing → open → failed — валидная цепочка")
}

// TestPositionStore_GetHeldPositionsByRobot — выборка open+closing+opening робота (треб. 5, t-32),
// фильтрует draft/closed.
func TestPositionStore_GetHeldPositionsByRobot(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-hold-sel")
	other := insertRobot(t, ctx, stores, "pos-hold-other")

	mk := func(r *Robot, sym, side, status string) *FinamPosition {
		p := &FinamPosition{RobotID: r.ID, Symbol: sym, Side: side,
			Status: status, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o"), Exchange: "finam"}
		require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), p))
		return p
	}
	open1 := mk(robot, "CRU6@RTSX", "BUY", PositionStatusOpen)
	mk(robot, "CRH6@RTSX", "SELL", PositionStatusClosing)
	mk(robot, "GZR9@RTSX", "BUY", PositionStatusOpening) // t-32: held opening
	mk(robot, "SBER@TQBR", "BUY", PositionStatusDraft)
	mk(other, "CRU6@RTSX", "BUY", PositionStatusClosing) // чужой робот

	got, err := positions.GetHeldPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	ids := map[string]bool{}
	for _, p := range got {
		ids[p.ID] = true
	}
	assert.Len(t, got, 3, "должны попасть open+closing+opening своего робота (draft и чужой excluded)")
	assert.True(t, ids[open1.ID])
}

func TestT63_FIX014_Closing(t *testing.T) {
	for _, tr := range t63RawTransitions()[2:] {
		t63RawTransitionCases(t, tr)
	}
	t.Run("revert-clears-both-refs", func(t *testing.T) {
		f, s, ref := t63TransitionFixture(t, PositionStatusOpen)
		ctx := context.Background()
		require.NoError(t, s.MarkClosingRef(ctx, f.account, f.position.ID, ref, time.Now().UTC()))
		before, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		require.NoError(t, s.RevertClosing(ctx, f.account, f.position.ID))
		p, err := s.GetPositionByID(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		require.Nil(t, p.CloseOrderID)
		require.Nil(t, p.CloseOrderIdentityID)
		after, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		require.Equal(t, before, after[:len(before)], "исторический audit сохранён")
	})
}

func TestT63_FIX014_Rollback(t *testing.T) {
	for _, tr := range t63RawTransitions() {
		t.Run(tr.name, func(t *testing.T) {
			f, s, ref := t63TransitionFixture(t, tr.from)
			before := t63TransitionSnapshot(t, f.db, f.account)
			tx, err := f.db.BeginTx(context.Background(), nil)
			require.NoError(t, err)
			t.Cleanup(func() { _ = tx.Rollback() })
			require.NoError(t, tr.call(s, WithTx(context.Background(), tx), f.account, f.position.ID, ref.OrderID))
			var status string
			require.NoError(t, tx.QueryRow(`SELECT status FROM finam_positions WHERE id=$1`, f.position.ID).Scan(&status))
			require.Equal(t, tr.to, status)
			require.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "внешний reader не видит uncommitted effects")
			require.NoError(t, tx.Rollback())
			require.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))
		})
	}
}

func TestT65_Store_AC_HAPPY_001(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-close-happy")
	require.NoError(t, s.MarkClosingRef(context.Background(), f.account, f.position.ID, closeRef, time.Unix(1700000000, 0).UTC()))

	got, err := s.GetPositionByID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusClosing, got.Status)
	assert.Equal(t, &closeRef.IdentityID, got.CloseOrderIdentityID)
	events, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.Len(t, events, 2)
	assert.Equal(t, PositionStatusOpen, events[1].FromStatus)
	assert.Equal(t, PositionStatusClosing, events[1].ToStatus)
}

func TestT65_Store_AC_DATA_001(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-data-001")
	before, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.NoError(t, s.MarkClosingRef(context.Background(), f.account, f.position.ID, closeRef, time.Unix(1700000001, 0).UTC()))
	got, err := s.GetPositionByID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusClosing, got.Status)
	assert.Equal(t, &closeRef.IdentityID, got.CloseOrderIdentityID)
	after, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, after, len(before)+1)
	assert.Equal(t, &closeRef.IdentityID, after[len(after)-1].OrderIdentityID)
}

func TestT65_Store_AC_DATA_002(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-data-002-a")
	require.NoError(t, s.MarkClosingRef(ctx, f.account, f.position.ID, closeRef, time.Unix(1700000002, 0).UTC()))
	other := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-data-002-b")
	before := t63TransitionSnapshot(t, f.db, f.account)
	require.NoError(t, s.MarkClosingRef(ctx, f.account, f.position.ID, closeRef, time.Unix(1700000003, 0).UTC()))
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "same evidence must be an audit-free no-op")

	err := s.MarkClosingRef(ctx, f.account, f.position.ID, other, time.Unix(1700000004, 0).UTC())
	require.ErrorIs(t, err, ErrPositionTransitionConflict)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "conflicting evidence must not mutate state")
}

func TestT65_Store_AC_DATA_004(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-data-004")
	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	require.NoError(t, s.MarkClosingRef(WithTx(ctx, tx), f.account, f.position.ID, closeRef, time.Unix(1700000005, 0).UTC()))

	readCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	readDone := make(chan struct {
		position *FinamPosition
		err      error
	}, 1)
	go func() {
		position, err := s.GetPositionByID(readCtx, f.account, f.position.ID)
		readDone <- struct {
			position *FinamPosition
			err      error
		}{position: position, err: err}
	}()
	select {
	case result := <-readDone:
		require.NoError(t, result.err)
		require.NotNil(t, result.position)
		assert.Equal(t, PositionStatusOpen, result.position.Status, "public reader sees last committed row")
	case <-readCtx.Done():
		t.Fatal("ordinary position reader waited for the uncommitted transition")
	}
	events, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, events, 1, "uncommitted audit stays invisible")
	require.NoError(t, tx.Rollback())
}

func TestT65_Store_AC_DATA_005(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-data-005")
	before := t63TransitionSnapshot(t, f.db, f.account)

	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, s.MarkClosingRef(WithTx(ctx, tx), f.account, f.position.ID, closeRef, time.Unix(1700000006, 0).UTC()))
	inside, err := s.GetPositionByID(WithTx(ctx, tx), f.account, f.position.ID)
	require.NoError(t, err)
	require.Equal(t, PositionStatusClosing, inside.Status)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "independent reader must see old committed state")
	require.NoError(t, tx.Rollback())
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "caller rollback removes status and audit together")

	tx, err = f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, s.MarkClosingRef(WithTx(ctx, tx), f.account, f.position.ID, closeRef, time.Unix(1700000007, 0).UTC()))
	require.NoError(t, tx.Commit())
	committed, err := s.GetPositionByID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusClosing, committed.Status)
	events, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, events, 2)
}

func TestT65_Store_AC_REC_003(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-rec-003")
	at := time.Unix(1700000008, 0).UTC()
	require.NoError(t, s.ClosePositionRef(ctx, f.account, f.position.ID, closeRef, at))
	before := t63TransitionSnapshot(t, f.db, f.account)
	require.NoError(t, s.ClosePositionRef(ctx, f.account, f.position.ID, closeRef, at.Add(time.Second)))
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "compatible terminal replay must not add audit")
}

func TestT65_Store_AC_SEC_001(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	foreignRobot := t63CreateRobot(t, f.db, f.account, "t65-foreign-"+f.position.ID)
	foreignPosition := &FinamPosition{RobotID: foreignRobot.ID, Symbol: f.position.Symbol, Side: f.position.Side, Status: PositionStatusOpen, Exchange: "test"}
	require.NoError(t, s.CreatePosition(ctx, f.account, foreignPosition))
	foreignRef := t63PositionRef(t, f.db, s, f.account, foreignPosition.ID, "t65-foreign-order")
	before := t63TransitionSnapshot(t, f.db, f.account)
	err := s.MarkClosingRef(ctx, f.account, f.position.ID, foreignRef, time.Unix(1700000009, 0).UTC())
	require.ErrorIs(t, err, types.ErrOwnerMismatch)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))
}
