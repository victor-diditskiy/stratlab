package store

import (
	"context"
	"database/sql"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты персистентного транзиента opening (t-32) в store (finam_positions /
// position_events): MarkOpening из draft (идемпотентен, недопустимый from), MarkOpen/MarkFailed
// из расширенных fromStatuses, ClosePosition из opening — ошибка. Запуск: нужен TEST_DATABASE_URL
// (как robot_infra_store_test.go); хелперы setupRobotInfraTestDB/insertRobot/strPtr — из этого пакета.

// TestPositionStore_MarkOpeningIdempotentAndInvalid — draft→opening идемпотентен (повторный вызов —
// no-op без дубля аудита); из не-draft — ошибка.
func TestPositionStore_MarkOpeningIdempotentAndInvalid(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-idem")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, t63TestAccountID, pos))

	require.NoError(t, positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, t63RefPtr(t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o1"))))
	require.NoError(t, positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, t63RefPtr(t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o1"))), "повторный MarkOpening — идемпотентен (AC-EDGE.10)")

	op, err := positions.GetPositionByID(ctx, t63TestAccountID, pos.ID)
	require.NoError(t, err)
	require.NotNil(t, op)
	assert.Equal(t, PositionStatusOpening, op.Status)
	require.NotNil(t, op.OpenOrderID)
	assert.Equal(t, "o1", *op.OpenOrderID)

	events, err := positions.GetPositionEventsByPositionID(ctx, t63TestAccountID, pos.ID)
	require.NoError(t, err)
	require.Len(t, events, 2, "создание + opening; повторный no-op не пишет аудит")

	// Из non-draft (open) MarkOpening — недопустим.
	require.NoError(t, positions.MarkOpenRef(ctx, t63TestAccountID, pos.ID, t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o2"), time.Now().UTC()))
	err = positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, t63RefPtr(t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o3")))
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition, "MarkOpening только из draft")
}

// TestPositionStore_MarkOpenFromOpening — opening → open разрешён (single-author, t-32): подтверждённая
// open из персистентного транзиента открытия.
func TestPositionStore_MarkOpenFromOpening(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-open")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, t63TestAccountID, pos))
	require.NoError(t, positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, nil))

	require.NoError(t, positions.MarkOpenRef(ctx, t63TestAccountID, pos.ID, t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o1"), time.Now().UTC()))

	op, err := positions.GetPositionByID(ctx, t63TestAccountID, pos.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, op.Status)
}

// TestPositionStore_MarkFailedFromOpening — opening → failed разрешён (t-32): открывающая заявка
// отклонена, транзиент откатывается в failed.
func TestPositionStore_MarkFailedFromOpening(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-fail")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, t63TestAccountID, pos))
	require.NoError(t, positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, t63RefPtr(t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o1"))))

	require.NoError(t, positions.MarkFailed(ctx, t63TestAccountID, pos.ID, "order-rejected"))

	op, err := positions.GetPositionByID(ctx, t63TestAccountID, pos.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusFailed, op.Status)
}

// TestPositionStore_ClosePositionFromOpeningError — ClosePosition НЕ из opening (AC-EDGE-OPEN.3):
// opening закрывается только через open (single-author), прямой близ по opening — ошибка.
func TestPositionStore_ClosePositionFromOpeningError(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-close")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, t63TestAccountID, pos))
	require.NoError(t, positions.MarkOpeningRef(ctx, t63TestAccountID, pos.ID, t63RefPtr(t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "o1"))))

	err := positions.ClosePositionRef(ctx, t63TestAccountID, pos.ID, t63PositionRef(t, db, positions, t63TestAccountID, pos.ID, "c1"), time.Now().UTC())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition, "ClosePosition из opening недопустима (AC-EDGE-OPEN.3)")
}

// t63PositionRef создаёт реальное owner evidence до успешного transition fixture.
func t63PositionRef(t *testing.T, db *sql.DB, positions *PositionStore, account, id, oid string) types.OrderRef {
	t.Helper()
	p, err := positions.GetPositionByID(context.Background(), account, id)
	require.NoError(t, err)
	require.NotNil(t, p)
	eid := ""
	if oid == "" {
		eid = "fixture-E-" + id
	}
	ref, err := NewOrderIdentityStore(db).RecordEvidence(context.Background(), OrderEvidence{AccountID: account, OrderID: oid, ExecID: eid, RobotID: &p.RobotID, PositionID: id, RunID: p.RunID, Symbol: p.Symbol, Side: p.Side})
	require.NoError(t, err)
	return ref
}
func t63RefPtr(ref types.OrderRef) *types.OrderRef { return &ref }

// t63TransitionSnapshot читает commit-состояние независимо от transaction испытуемого writer.
func t63TransitionSnapshot(t *testing.T, db dbQuerier, account string) []string {
	t.Helper()
	var result []string
	for _, q := range []string{
		`SELECT COALESCE(jsonb_agg(to_jsonb(p) ORDER BY id),'[]'::jsonb)::text FROM finam_positions p WHERE account_id=$1`,
		`SELECT COALESCE(jsonb_agg(to_jsonb(e) ORDER BY e.id),'[]'::jsonb)::text FROM position_events e WHERE position_id IN (SELECT id::text FROM finam_positions WHERE account_id=$1)`,
		`SELECT COALESCE(jsonb_agg(to_jsonb(i) ORDER BY id),'[]'::jsonb)::text FROM finam_order_identities i WHERE account_id=$1`,
		`SELECT COALESCE(jsonb_agg(to_jsonb(o) ORDER BY id),'[]'::jsonb)::text FROM finam_orders o WHERE account_id=$1`,
	} {
		var value string
		require.NoError(t, db.QueryRowContext(context.Background(), q, account).Scan(&value))
		result = append(result, value)
	}
	return result
}

func t63TransitionFixture(t *testing.T, status string) (identityFixture, *PositionStore, types.OrderRef) {
	t.Helper()
	f := newIdentityFixture(t)
	_, err := f.db.Exec(`UPDATE finam_positions SET status=$2 WHERE id=$1`, f.position.ID, status)
	require.NoError(t, err)
	ref, err := NewOrderIdentityStore(f.db).RecordEvidence(context.Background(), f.evidence("O-"+f.position.ID, "E-"+f.position.ID))
	require.NoError(t, err)
	return f, NewPositionStore(f.db), ref
}

type t63RawTransition struct {
	name, from, to string
	call           func(*PositionStore, context.Context, string, string, string) error
}

func t63RawTransitions() []t63RawTransition {
	return []t63RawTransition{
		{"opening", PositionStatusDraft, PositionStatusOpening, func(s *PositionStore, c context.Context, a, p, o string) error { return s.MarkOpening(c, a, p, o) }},
		{"open", PositionStatusOpening, PositionStatusOpen, func(s *PositionStore, c context.Context, a, p, o string) error {
			return s.MarkOpen(c, a, p, o, time.Now().UTC())
		}},
		{"closing", PositionStatusOpen, PositionStatusClosing, func(s *PositionStore, c context.Context, a, p, o string) error {
			return s.MarkClosing(c, a, p, o, time.Now().UTC())
		}},
		{"set-close", PositionStatusClosing, PositionStatusClosing, func(s *PositionStore, c context.Context, a, p, o string) error { return s.SetCloseOrderID(c, a, p, o) }},
		{"closed", PositionStatusClosing, PositionStatusClosed, func(s *PositionStore, c context.Context, a, p, o string) error {
			return s.ClosePosition(c, a, p, o, time.Now().UTC())
		}},
	}
}

func t63RawTransitionCases(t *testing.T, tr t63RawTransition, noop ...bool) {
	t.Helper()
	t.Run(tr.name, func(t *testing.T) {
		if len(noop) == 0 {
			t.Run("persisted-O", func(t *testing.T) {
				f, s, ref := t63TransitionFixture(t, tr.from)
				before := t63TransitionSnapshot(t, f.db, f.account)
				require.NoError(t, tr.call(s, context.Background(), f.account, f.position.ID, ref.OrderID))
				p, err := s.GetPositionByID(context.Background(), f.account, f.position.ID)
				require.NoError(t, err)
				require.Equal(t, tr.to, p.Status)
				if tr.name == "opening" || tr.name == "open" {
					require.Equal(t, &ref.IdentityID, p.OpenOrderIdentityID)
					require.Equal(t, &ref.OrderID, p.OpenOrderID)
				} else {
					require.Equal(t, &ref.IdentityID, p.CloseOrderIdentityID)
					require.Equal(t, &ref.OrderID, p.CloseOrderID)
				}
				after := t63TransitionSnapshot(t, f.db, f.account)
				require.Equal(t, before[2:], after[2:], "adapter не пишет identity/aliases/payload")
				ev, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
				require.NoError(t, err)
				if tr.name == "set-close" {
					require.Len(t, ev, 1)
				} else {
					require.Len(t, ev, 2)
					require.Equal(t, &ref.IdentityID, ev[1].OrderIdentityID)
					require.Equal(t, &ref.OrderID, ev[1].OrderID)
				}
				require.NoError(t, tr.call(s, context.Background(), f.account, f.position.ID, ref.OrderID))
				require.Equal(t, after, t63TransitionSnapshot(t, f.db, f.account), "повтор не пишет audit/timestamps/refs")
			})
		}
		if len(noop) > 0 {
			tr.from = tr.to
		}
		for _, kind := range []string{"missing", "E-only", "foreign-account", "foreign-robot", "foreign-position", "unresolved", "ambiguous"} {
			t.Run(kind, func(t *testing.T) {
				f, s, ref := t63TransitionFixture(t, tr.from)
				ctx := context.Background()
				oid := ref.OrderID
				switch kind {
				case "missing":
					oid = "missing-" + f.position.ID
				case "E-only":
					e := f.evidence("", "only-E-"+f.position.ID)
					_, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
					require.NoError(t, err)
					oid = e.ExecID
				case "foreign-account":
					other := newIdentityFixture(t)
					r, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, other.evidence("other-O-"+f.position.ID, ""))
					require.NoError(t, err)
					oid = r.OrderID
				case "foreign-robot", "foreign-position":
					robot := f.robot
					if kind == "foreign-robot" {
						robot = t63CreateRobot(t, f.db, f.account, "other-"+f.position.ID)
					}
					p := &FinamPosition{RobotID: robot.ID, Symbol: f.position.Symbol, Side: "BUY", Status: PositionStatusOpen, Exchange: "test"}
					require.NoError(t, s.CreatePosition(ctx, f.account, p))
					r, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, OrderEvidence{AccountID: f.account, OrderID: "other-O-" + f.position.ID, RobotID: &robot.ID, PositionID: p.ID, Symbol: p.Symbol, Side: p.Side})
					require.NoError(t, err)
					oid = r.OrderID
				}
				before := t63TransitionSnapshot(t, f.db, f.account)
				// Повреждённый read-model изолирован в TEMP table: production constraints не снимаются.
				var tx *sql.Tx
				if kind == "unresolved" || kind == "ambiguous" {
					var err error
					tx, err = f.db.BeginTx(ctx, nil)
					require.NoError(t, err)
					t.Cleanup(func() { _ = tx.Rollback() })
					_, err = tx.Exec(`CREATE TEMP TABLE finam_order_identities ON COMMIT DROP AS SELECT * FROM public.finam_order_identities`)
					require.NoError(t, err)
					if kind == "unresolved" {
						_, err = tx.Exec(`UPDATE finam_order_identities SET unresolved_legacy=true WHERE id=$1`, ref.IdentityID)
					} else {
						_, err = tx.Exec(`INSERT INTO finam_order_identities SELECT * FROM finam_order_identities WHERE id=$1`, ref.IdentityID)
					}
					require.NoError(t, err)
					ctx = WithTx(ctx, tx)
				}
				var uncommittedBefore []string
				if tx != nil {
					uncommittedBefore = t63TransitionSnapshot(t, tx, f.account)
				}
				err := tr.call(s, ctx, f.account, f.position.ID, oid)
				require.Error(t, err)
				if kind == "unresolved" {
					require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				}
				if kind == "ambiguous" {
					require.ErrorIs(t, err, types.ErrIdentityConflict)
				}
				if tx != nil {
					require.Equal(t, uncommittedBefore, t63TransitionSnapshot(t, tx, f.account), "refusal не оставляет effects даже внутри caller transaction")
					require.NoError(t, tx.Rollback())
				}
				require.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))
			})
		}
	})
}

func TestT63_FIX014_Opening(t *testing.T) {
	for _, tr := range t63RawTransitions()[:2] {
		t63RawTransitionCases(t, tr)
	}
	t.Run("draft-nil-ref", func(t *testing.T) {
		f, s, _ := t63TransitionFixture(t, PositionStatusDraft)
		require.NoError(t, s.MarkOpeningRef(context.Background(), f.account, f.position.ID, nil))
		p, err := s.GetPositionByID(context.Background(), f.account, f.position.ID)
		require.NoError(t, err)
		require.Nil(t, p.OpenOrderID)
		require.Nil(t, p.OpenOrderIdentityID)
		ev, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
		require.NoError(t, err)
		require.Nil(t, ev[1].OrderID)
		require.Nil(t, ev[1].OrderIdentityID)
	})
}

func TestT63_FIX014_OwnerBeforeNoop(t *testing.T) {
	for _, tr := range t63RawTransitions() {
		t63RawTransitionCases(t, tr, true)
	}
}

// AC-DATA-015: E-only остаётся canonical UUID+E, raw O и audit O — настоящий SQL NULL.
func TestT63_AC_DATA_015_Store(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusDraft)
	ctx := context.Background()
	ref, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, f.evidence("", "typed-only-E"))
	require.NoError(t, err)
	require.NoError(t, s.MarkOpeningRef(ctx, f.account, f.position.ID, &ref))
	require.NoError(t, s.MarkOpenRef(ctx, f.account, f.position.ID, ref, time.Now().UTC()))
	require.NoError(t, s.MarkClosingRef(ctx, f.account, f.position.ID, ref, time.Now().UTC()))
	require.NoError(t, s.ClosePositionRef(ctx, f.account, f.position.ID, ref, time.Now().UTC()))
	var count int
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM position_events WHERE position_id=$1 AND order_identity_id=$2 AND order_id IS NULL`, f.position.ID, ref.IdentityID).Scan(&count))
	require.Equal(t, 4, count)
	p, err := s.GetPositionByID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Nil(t, p.OpenOrderID)
	require.Nil(t, p.CloseOrderID)
	require.Equal(t, &ref.IdentityID, p.OpenOrderIdentityID)
	require.Equal(t, &ref.IdentityID, p.CloseOrderIdentityID)
}

func TestT63TypedTransitionOwners(t *testing.T) {
	f, s, ref := t63TransitionFixture(t, PositionStatusOpening)
	ctx := context.Background()
	other := &FinamPosition{RobotID: f.robot.ID, Symbol: f.position.Symbol, Side: "BUY", Status: PositionStatusOpening, Exchange: "test"}
	require.NoError(t, s.CreatePosition(ctx, f.account, other))
	for _, method := range []struct {
		name string
		call func(types.OrderRef) error
	}{
		{"set-open", func(r types.OrderRef) error { return s.SetOpenOrderRef(ctx, f.account, other.ID, r) }},
		{"set-close", func(r types.OrderRef) error { return s.SetCloseOrderRef(ctx, f.account, other.ID, r) }},
		{"opening-noop", func(r types.OrderRef) error { return s.MarkOpeningRef(ctx, f.account, other.ID, &r) }},
		{"open", func(r types.OrderRef) error { return s.MarkOpenRef(ctx, f.account, other.ID, r, time.Now()) }},
		{"closing", func(r types.OrderRef) error { return s.MarkClosingRef(ctx, f.account, other.ID, r, time.Now()) }},
		{"set-close-id-noop", func(r types.OrderRef) error { return s.SetCloseOrderIDRef(ctx, f.account, other.ID, r) }},
		{"closed", func(r types.OrderRef) error { return s.ClosePositionRef(ctx, f.account, other.ID, r, time.Now()) }},
	} {
		t.Run(method.name, func(t *testing.T) {
			before := t63TransitionSnapshot(t, f.db, f.account)
			require.ErrorIs(t, method.call(ref), types.ErrOwnerMismatch)
			require.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))
		})
	}
	bad := ref
	bad.OrderID = "fabricated"
	before := t63TransitionSnapshot(t, f.db, f.account)
	require.ErrorIs(t, s.SetOpenOrderRef(ctx, f.account, f.position.ID, bad), types.ErrIdentityConflict)
	require.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))
	// Поздний run того же robot допустим для close identity.
	run, err := NewStore(f.db).Runs.AcquireRun(ctx, f.account, f.robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	e := f.evidence("later-run-O", "")
	e.RunID = &run.ID
	late, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
	require.NoError(t, err)
	require.NoError(t, s.MarkOpenRef(ctx, f.account, f.position.ID, ref, time.Now()))
	require.NoError(t, s.MarkClosingRef(ctx, f.account, f.position.ID, late, time.Now()))
}
