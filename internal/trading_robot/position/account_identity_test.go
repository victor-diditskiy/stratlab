package position

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func assertOrderRefContract(t *testing.T) {
	t.Helper()
	id := uuid.New()
	eOnly, err := types.NewOrderRef("account-A", id, "", "same")
	require.NoError(t, err)
	require.False(t, eOnly.HasOrderID())
	require.True(t, eOnly.HasExecID())
	oOnly, err := types.NewOrderRef("account-A", uuid.New(), "same", "")
	require.NoError(t, err)
	require.NotEqual(t, eOnly.IdentityID, oOnly.IdentityID, "equal raw values in different namespaces are not aliases")
	pair, err := types.NewOrderRef("account-A", id, "order", "same")
	require.NoError(t, err)
	require.Equal(t, id, pair.IdentityID, "proved O/E pair keeps canonical identity")
	_, err = types.NewOrderRef("account-B", uuid.Nil, "order", "")
	require.ErrorIs(t, err, types.ErrInvalidIdentity)
}

func TestOrderRefPrimitiveContract(t *testing.T) { assertOrderRefContract(t) }

// t65BaselineEvidenceProfile моделирует только старый persisted raw-ID контракт.
// Это compatibility fixture и не подключается к production PositionBook/store API.
type t65BaselineEvidenceProfile struct {
	persistedCloseOrderID string
}

func (p t65BaselineEvidenceProfile) sameEffect(incomingRawOrderID string) bool {
	return p.persistedCloseOrderID != "" && p.persistedCloseOrderID == incomingRawOrderID
}

type t65BaselineCloseFixture struct {
	status       string
	closeOrderID string
	auditWrites  int
	pending      bool
}

func (f *t65BaselineCloseFixture) applyCloseEvidence(orderID string) {
	if f.status == store.PositionStatusClosed && (t65BaselineEvidenceProfile{persistedCloseOrderID: f.closeOrderID}).sameEffect(orderID) {
		f.pending = false
		return
	}
	if f.status != store.PositionStatusOpen && f.status != store.PositionStatusClosing {
		return
	}
	f.status = store.PositionStatusClosed
	f.closeOrderID = orderID
	f.auditWrites++
	f.pending = false
}

func (f *t65BaselineCloseFixture) applyResult(orderID string) { f.applyCloseEvidence(orderID) }
func (f *t65BaselineCloseFixture) applyStream(orderID string) { f.applyCloseEvidence(orderID) }

func t65ScopedSameEffect(accountID string, persisted, incoming types.OrderRef) bool {
	return accountID != "" && persisted.AccountID == accountID && incoming.AccountID == accountID &&
		persisted.IdentityID != uuid.Nil && persisted.IdentityID == incoming.IdentityID
}

func TestT65_Contract_EvidenceProfiles(t *testing.T) {
	t.Run("baseline_fixture_accepts_nonempty_exact_raw_id", func(t *testing.T) {
		profile := t65BaselineEvidenceProfile{persistedCloseOrderID: "baseline-order"}
		require.True(t, profile.sameEffect("baseline-order"))
		require.False(t, profile.sameEffect(""), "empty raw IDs never prove same effect")
	})

	t.Run("baseline_result_and_stream_orders_share_state_oracle", func(t *testing.T) {
		for _, schedule := range []struct {
			name   string
			first  func(*t65BaselineCloseFixture, string)
			second func(*t65BaselineCloseFixture, string)
		}{
			{name: "result-first", first: (*t65BaselineCloseFixture).applyResult, second: (*t65BaselineCloseFixture).applyStream},
			{name: "stream-first", first: (*t65BaselineCloseFixture).applyStream, second: (*t65BaselineCloseFixture).applyResult},
		} {
			t.Run(schedule.name, func(t *testing.T) {
				fixture := &t65BaselineCloseFixture{status: store.PositionStatusClosing, closeOrderID: "baseline-order", pending: true}
				schedule.first(fixture, "baseline-order")
				schedule.second(fixture, "baseline-order")
				require.Equal(t, store.PositionStatusClosed, fixture.status)
				require.Equal(t, 1, fixture.auditWrites, "same persisted raw evidence is applied once")
				require.False(t, fixture.pending, "terminal same-effect result permits exact pending cleanup")
			})
		}
	})

	t.Run("scoped_identity_accepts_alias_variation", func(t *testing.T) {
		identity := uuid.MustParse("00000000-0000-4000-8000-000000000065")
		persisted, err := types.NewOrderRef("account-A", identity, "order-alias", "")
		require.NoError(t, err)
		incoming, err := types.NewOrderRef("account-A", identity, "", "exec-alias")
		require.NoError(t, err)
		require.True(t, t65ScopedSameEffect("account-A", persisted, incoming), "same identity remains authoritative across partial aliases")
	})

	t.Run("raw_order_exec_collision_is_not_identity", func(t *testing.T) {
		persisted, err := types.NewOrderRef("account-A", uuid.MustParse("00000000-0000-4000-8000-000000000066"), "shared-raw", "")
		require.NoError(t, err)
		incoming, err := types.NewOrderRef("account-A", uuid.MustParse("00000000-0000-4000-8000-000000000067"), "", "shared-raw")
		require.NoError(t, err)
		require.False(t, t65ScopedSameEffect("account-A", persisted, incoming))
	})

	t.Run("foreign_account_does_not_match", func(t *testing.T) {
		identity := uuid.MustParse("00000000-0000-4000-8000-000000000068")
		persisted, err := types.NewOrderRef("account-A", identity, "order-A", "")
		require.NoError(t, err)
		incoming, err := types.NewOrderRef("account-B", identity, "order-B", "")
		require.NoError(t, err)
		require.False(t, t65ScopedSameEffect("account-A", persisted, incoming))
	})
}

func TestT63_AC_EDGE_005_Unit(t *testing.T) {
	orders := newFakeLocalOrders()
	got, err := orders.GetOrderByID(context.Background(), "", "")
	require.NoError(t, err)
	require.Nil(t, got, "empty aliases must not select the first order")
}

func assertTradeOutcomes(t *testing.T) {
	t.Helper()
	f := newFakeTrades()
	trade := &store.FinamTrade{TradeID: "T-1", PositionID: "P-1", Symbol: "S", Side: "BUY", Price: 10, Size: decimal.RequireFromString("1.0"), TransactAt: time.Unix(1, 0)}
	inserted, err := insertTradeWithRetry(context.Background(), f, trade, 3, 0, 0)
	require.NoError(t, err)
	require.True(t, inserted)
	replay := *trade
	replay.Size = decimal.RequireFromString("1.00")
	inserted, err = insertTradeWithRetry(context.Background(), f, &replay, 3, 0, 0)
	require.NoError(t, err)
	require.False(t, inserted)
	require.Len(t, f.trades, 1)
	conflict := *trade
	conflict.Size = decimal.RequireFromString("1.5")
	before := f.calls
	inserted, err = insertTradeWithRetry(context.Background(), f, &conflict, 3, 0, 0)
	require.False(t, inserted)
	require.ErrorIs(t, err, types.ErrContentConflict)
	require.Equal(t, before+1, f.calls, "content conflict is not transient retry")
}

func TestT63TradeOutcomes(t *testing.T)          { assertTradeOutcomes(t) }
func TestT63_AC_DATA_013_Component(t *testing.T) { assertTradeOutcomes(t) }
func TestT63_AC_DATA_014_Component(t *testing.T) { assertTradeOutcomes(t) }
func TestT63_AC_ERR_010_Component(t *testing.T)  { assertTradeOutcomes(t) }
func TestT63_AC_COMP_004_Component(t *testing.T) { assertTradeOutcomes(t) }

// Отказ проверяется через оба production entry points, до сегмента и evidence write.
func TestT63AttributionBeforeEffects(t *testing.T) {
	for _, mode := range []string{"conflict", "outage", "different_exec_id", "symbol"} {
		t.Run(mode, func(t *testing.T) {
			positions, local, trades := newFakePositions(), newFakeLocalOrders(), newFakeTrades()
			book := NewPositionBook("account-1", positions, local, newFakeOrders(), testRisk(), nil, zap.NewNop())
			book.trades = trades
			p := seedOpenPosition(t, positions, local)
			local.addAttrOrder(p.ID, "O", "BUY", p.RobotID, 0)
			comment := p.RobotID + ":" + p.ID + ":BUY"
			expected := types.ErrIdentityConflict
			if mode == "conflict" {
				comment = p.RobotID + ":another-position:BUY"
			}
			if mode == "outage" {
				local.fail = assertErr{}
				expected = local.fail
			}
			if mode == "symbol" {
				ev := tradeEvent("T", "O", comment, 100, 1, v1.Side_SIDE_BUY)
				ev.Symbol = "WRONG"
				require.ErrorIs(t, book.ApplyTrade(context.Background(), ev), expected)
			} else {
				ev := events.OrderStateEvent{AccountID: "account-1", OrderID: "O", Comment: comment, Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(1)}
				if mode == "different_exec_id" {
					ev.ExecID = "other-E"
					require.NoError(t, book.ApplyOrderState(context.Background(), ev), "ExecId from another operation does not conflict with the known OrderId")
					require.Equal(t, store.PositionStatusOpen, positions.pos[p.ID].Status)
					require.Equal(t, "O-x", local.orders[p.ID][0].ExecID, "incoming operation ExecId must not replace the canonical value")
					require.True(t, local.orders[p.ID][0].FilledQuantity.Equal(decimal.NewFromInt(1)), "fill write-through uses OrderId only")
					return
				}
				require.ErrorIs(t, book.ApplyOrderState(context.Background(), ev), expected)
				require.ErrorIs(t, book.ApplyTrade(context.Background(), tradeEvent("T", "O", comment, 100, 1, v1.Side_SIDE_BUY)), expected)
			}
			require.False(t, book.hasRobot(p.RobotID))
			require.Zero(t, trades.calls)
			require.Zero(t, positions.countMarkOpen)
			require.Zero(t, local.orders[p.ID][0].FilledQuantity.Sign())
			require.Equal(t, "O-x", local.orders[p.ID][0].ExecID)
		})
	}
}

func TestT63TradeReplayDoesNotCreateSegment(t *testing.T) {
	positions, local, trades := newFakePositions(), newFakeLocalOrders(), newFakeTrades()
	makeBook := func() *PositionBook {
		b := NewPositionBook("account-1", positions, local, newFakeOrders(), testRisk(), nil, zap.NewNop())
		b.trades = trades
		return b
	}
	p := seedOpenPosition(t, positions, local)
	ev := tradeEvent("T", "O", p.RobotID+":"+p.ID+":BUY", 100, 1, v1.Side_SIDE_BUY)
	inserted, err := makeBook().applyTradeOutcome(context.Background(), ev)
	require.NoError(t, err)
	require.True(t, inserted)
	fresh := makeBook()
	inserted, err = fresh.applyTradeOutcome(context.Background(), ev)
	require.NoError(t, err)
	require.False(t, inserted)
	require.False(t, fresh.hasRobot(p.RobotID))
	require.Len(t, trades.trades, 1)
}

func TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills(t *testing.T) {
	positions := newFakePositions()
	local := newFakeLocalOrders()
	fo := newFakeOrders()
	seg := newTestBookFull(positions, local, fo)
	p := &store.FinamPosition{RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusDraft}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	openID, closeID := uuid.New(), uuid.New()
	openRef := types.OrderRef{AccountID: "account-1", IdentityID: openID, ExecID: "E-open"}
	closeRef := types.OrderRef{AccountID: "account-1", IdentityID: closeID, OrderID: "O-close"}
	local.known[openID] = store.KnownOrder{Ref: openRef, RobotID: ptrStr(p.RobotID), PositionID: ptrStr(p.ID), Symbol: ptrStr(p.Symbol), Side: ptrStr("BUY"), ObservedFilledQuantity: types.OptionalDecimal{Value: decimal.RequireFromString("1.25"), Present: true}}
	local.known[closeID] = store.KnownOrder{Ref: closeRef, RobotID: ptrStr(p.RobotID), PositionID: ptrStr(p.ID), Symbol: ptrStr(p.Symbol), Side: ptrStr("SELL"), ObservedFilledQuantity: types.OptionalDecimal{Value: decimal.RequireFromString("0.75"), Present: true}}

	restored, err := seg.tryRestoreFromLocalOrder(context.Background(), p)
	require.ErrorContains(t, err, "has no OrderId")
	require.False(t, restored)
	stored, err := positions.GetPositionByID(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusDraft, stored.Status)
	require.Nil(t, stored.OpenOrderIdentityID, "E-only local identity cannot restore a broker order reference")

	openFilled, closeFilled, err := seg.fillBreakdown(context.Background(), p)
	require.NoError(t, err)
	require.True(t, openFilled.Equal(decimal.RequireFromString("1.25")))
	require.True(t, closeFilled.Equal(decimal.RequireFromString("0.75")))
}

func TestT74RestoreHeldRejectsExecIDOnlyLocalOrder(t *testing.T) {
	positions, local, fo := newFakePositions(), newFakeLocalOrders(), newFakeOrders()
	seg := newTestBookFull(positions, local, fo)
	p := createPosition(t, positions, seg, store.PositionStatusOpen)
	seedHeld(seg, p)
	identityID := uuid.New()
	ref := types.OrderRef{AccountID: "account-1", IdentityID: identityID, ExecID: "placement-operation-E"}
	local.known[identityID] = store.KnownOrder{Ref: ref, RobotID: ptrStr(p.RobotID), PositionID: ptrStr(p.ID), Symbol: ptrStr(p.Symbol), Side: ptrStr("BUY")}

	err := seg.RestorePositions(context.Background(), seg.runID, "account-1", p.Symbol)
	require.ErrorContains(t, err, "has no OrderId")
	stored, err := positions.GetPositionByID(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "E-only recovery evidence must not change held position state")
}

func TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead(t *testing.T) {
	positions, local, trades := newFakePositions(), newFakeLocalOrders(), newFakeTrades()
	book := NewPositionBook("account-1", positions, local, newFakeOrders(), testRisk(), nil, zap.NewNop())
	book.trades = trades
	p := seedOpenPosition(t, positions, local)
	local.addAttrOrder(p.ID, "O-orphan", "BUY", p.RobotID, 0)
	known := local.orders[p.ID][0]
	identityID := known.IdentityID
	stored := &store.FinamTrade{AccountID: "account-1", TradeID: "orphan-trade", OrderID: known.OrderID,
		OrderIdentityID: &identityID, PositionID: p.ID, RobotID: ptrStr(p.RobotID), Symbol: p.Symbol,
		Side: "BUY", Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Unix(100, 0)}
	trades.trades = append(trades.trades, stored)

	positions.mu.Lock()
	delete(positions.pos, p.ID) // retained trade and identity outlive their historical position parent
	positions.mu.Unlock()
	ev := &events.TradeEvent{AccountID: "account-1", TradeID: stored.TradeID, OrderID: stored.OrderID,
		Comment: p.RobotID + ":" + p.ID + ":BUY", Symbol: p.Symbol, Side: v1.Side_SIDE_BUY,
		Price: 100, Size: decimal.NewFromInt(1), TransactAt: stored.TransactAt}
	require.NoError(t, book.ApplyTrade(context.Background(), ev))
	require.Equal(t, 1, trades.calls)
	require.Len(t, trades.trades, 1, "exact orphan replay does not insert a second trade")
	require.False(t, book.hasRobot(p.RobotID), "replay is a no-op before segment creation")
}

func TestT63RecoveryKeepsSubunitObservedFill(t *testing.T) {
	positions, local, fo := newFakePositions(), newFakeLocalOrders(), newFakeOrders()
	seg := newTestBookFull(positions, local, fo)
	p := &store.FinamPosition{RobotID: "robot-1", Symbol: "SiU6@RTSX", Side: "BUY", Status: store.PositionStatusOpening}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	identityID := uuid.New()
	local.known[identityID] = store.KnownOrder{Ref: types.OrderRef{AccountID: "account-1", IdentityID: identityID, OrderID: "O-subunit"},
		RobotID: ptrStr(p.RobotID), PositionID: ptrStr(p.ID), Symbol: ptrStr(p.Symbol), Side: ptrStr("BUY"),
		ObservedFilledQuantity: types.OptionalDecimal{Value: decimal.RequireFromString("0.25"), Present: true}}

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "account-1", p.Symbol))
	stored, err := positions.GetPositionByID(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "fractional observed fill is not truncated to int zero")
	require.Equal(t, &identityID, stored.OpenOrderIdentityID)
	require.Nil(t, local.known[identityID].Payload, "recovery must not fabricate a local order payload")
}

// Отдельная historical schema позволяет проверять настоящий restart после D1/D3.
func t63R11PositionDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	u, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	name := "t63_book_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminURL := *u
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	u.Path = "/" + name
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
		_, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`)
		require.NoError(t, err)
		require.NoError(t, admin.Close())
	})
	t63R11PositionMigrate(t, u.String(), "20260926000002")
	return db, u.String()
}
func t63R11PositionMigrate(t *testing.T, dsn, version string) {
	t.Helper()
	dir, err := filepath.Abs("../../../migrations")
	require.NoError(t, err)
	output, err := exec.Command("goose", "-dir", dir, "postgres", dsn, "up-to", version).CombinedOutput()
	require.NoError(t, err, "%s", strings.ReplaceAll(string(output), dsn, "<test-db>"))
}
func t63R11Book(t *testing.T, dsn string) (*PositionBook, *sql.DB) {
	t.Helper()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	b := NewPositionBook("1993176", BindPositionStore("1993176", store.NewPositionStore(db)), BindLocalOrders("1993176", store.NewOrderStore(db)), newFakeOrders(), testRisk(), nil, zap.NewNop())
	b.SetTradeStore(BindTradesStore("1993176", store.NewTradeStore(db)))
	return b, db
}
func t63R11PositionSource(t *testing.T, db *sql.DB) string {
	t.Helper()
	var value string
	require.NoError(t, db.QueryRow(`SELECT jsonb_build_object(
 'orders',(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM finam_orders o),
 'trades',(SELECT jsonb_agg(to_jsonb(t) ORDER BY trade_id) FROM finam_trades t),
 'positions',(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM finam_positions p),
 'robots',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM robots r),
 'runs',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM robot_runs r),
 'identities',(SELECT jsonb_agg(to_jsonb(i) ORDER BY id) FROM finam_order_identities i))::text`).Scan(&value))
	return value
}
func t63R11LegacyPosition(t *testing.T, orphan bool) (*sql.DB, string, string, string, string) {
	t.Helper()
	db, dsn := t63R11PositionDB(t)
	robot, position, id := uuid.NewString(), uuid.NewString(), uuid.NewString()
	var owner any = robot
	if orphan {
		owner = nil
	} else {
		_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status) VALUES($1,'r11','test','X','test','stopped')`, robot)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange) VALUES($1,$2,'X','BUY','open','test')`, position, robot)
		require.NoError(t, err)
	}
	raw, execID := "legacy-E", "legacy-E"
	if orphan {
		raw = "orphan-O"
		execID = "orphan-E"
	}
	_, err := db.Exec(`INSERT INTO finam_orders(id,order_id,exec_id,robot_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at) VALUES($1,$2,$3,$4,$5,'BUY','X','NEW',2,1.25,'2025-01-02T00:00:00Z')`, id, raw, execID, owner, position)
	require.NoError(t, err)
	if orphan {
		_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,robot_id,position_id,symbol,side,price,size,transact_at,comment) VALUES('orphan-T',$1,$2,$3,'X','BUY',10,1.25,'2025-01-02T00:00:00Z',$4)`, raw, robot, position, robot+":"+position+":BUY")
		require.NoError(t, err)
	}
	t63R11PositionMigrate(t, dsn, "20261002000001")
	return db, dsn, robot, position, id
}
func TestT63R11LegacyRecovery(t *testing.T) {
	t.Run("AC_REC_007", t63R11MigratedRestart)
	t.Run("AC_DATA_015", t63R11TypedPosition)
	t.Run("AC_COMP_004", t63R11FinancialReplay)
	t.Run("AC_REC_002", t63R11EarlyRestart)
	t.Run("AC_REC_004", func(t *testing.T) { t63R11OrphanBook(t, false, false) })
	t.Run("AC_REC_005", func(t *testing.T) { t63R11OrphanBook(t, true, false) })
	t.Run("AC_REC_006", func(t *testing.T) { t63R11OrphanBook(t, false, true) })
}
func t63R11MigratedRestart(t *testing.T) {
	for _, withComment := range []bool{false, true} {
		name := "without_comment"
		if withComment {
			name = "with_comment"
		}
		t.Run(name, func(t *testing.T) {
			db, dsn, robot, position, sourceID := t63R11LegacyPosition(t, false)
			ctx := context.Background()
			var before string
			require.NoError(t, db.QueryRow(`SELECT to_jsonb(o)::text FROM finam_orders o WHERE id=$1`, sourceID).Scan(&before))
			old, err := store.NewOrderStore(db).GetOrderByID(ctx, "1993176", "", "legacy-E")
			require.NoError(t, err)
			book, _ := t63R11Book(t, dsn)
			comment := ""
			if withComment {
				comment = robot + ":" + position + ":BUY"
			}
			require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: "linked-O", ExecID: "legacy-E", Comment: comment, Status: orders.OrderStatus_ORDER_STATUS_NEW}))
			fresh, reader := t63R11Book(t, dsn)
			ev := tradeEvent("r11-T", "linked-O", "", 10, 1.25, v1.Side_SIDE_BUY)
			ev.AccountID = "1993176"
			ev.Symbol = "X"
			inserted, err := fresh.applyTradeOutcome(ctx, ev)
			require.NoError(t, err)
			trades, err := store.NewTradeStore(reader).FindByPositionID(ctx, "1993176", position)
			require.NoError(t, err)
			if !withComment {
				require.False(t, inserted, "ExecId alone cannot attribute an order or trade across streams")
				require.Empty(t, trades)
				p, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
				require.NoError(t, err)
				require.Nil(t, p.OpenOrderID)
				return
			}
			require.True(t, inserted)
			require.Len(t, trades, 1)
			require.NotEqual(t, old.IdentityID, *trades[0].OrderIdentityID, "OrderId evidence must not alias the historical ExecId identity")
			require.Equal(t, &robot, trades[0].RobotID)
			p, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
			require.NoError(t, err)
			require.Equal(t, trades[0].OrderIdentityID, p.OpenOrderIdentityID)
			require.Equal(t, "linked-O", *p.OpenOrderID)
			require.Nil(t, p.EntryFillPrice, "открытая позиция не получает финансовые агрегаты")
			lens := computeTradeLens(p, trades)
			require.True(t, lens.entryQty.Equal(decimal.RequireFromString("1.25")))
			snapshot := t63R11PositionSource(t, reader)
			again, _ := t63R11Book(t, dsn)
			inserted, err = again.applyTradeOutcome(ctx, ev)
			require.NoError(t, err)
			require.False(t, inserted)
			require.False(t, again.hasRobot(robot))
			require.Equal(t, snapshot, t63R11PositionSource(t, reader))
			var after string
			require.NoError(t, reader.QueryRow(`SELECT to_jsonb(o)::text FROM finam_orders o WHERE id=$1`, sourceID).Scan(&after))
			require.Equal(t, before, after, "historical E-only row remains unchanged")
		})
	}
}
func t63R11EarlyRestart(t *testing.T) {
	_, dsn, robot, position, _ := t63R11LegacyPosition(t, false)
	ctx := context.Background()
	early, db := t63R11Book(t, dsn)
	require.NoError(t, early.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: "early-O", ExecID: "early-E", Comment: robot + ":" + position + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_NEW}))
	known, err := store.NewOrderIdentityStore(db).LookupKnownOrder(ctx, "1993176", "early-O", "")
	require.NoError(t, err)
	payload, err := store.NewOrderStore(db).GetOrderByID(ctx, "1993176", "early-O", "")
	require.NoError(t, err)
	require.Nil(t, payload)
	fresh, reader := t63R11Book(t, dsn)
	require.False(t, fresh.hasRobot(robot))
	late := &store.FinamOrder{AccountID: "1993176", ExecID: "early-E", RobotID: &robot, PositionID: position, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(2)}
	ref, added, err := store.NewOrderStore(reader).CreateOrderRef(ctx, "1993176", late)
	require.NoError(t, err)
	require.True(t, added)
	require.NotEqual(t, known.Ref.IdentityID, ref.IdentityID, "operation ExecId must not alias the OrderId identity")
	for _, pair := range [][2]string{{"early-O", ""}, {"", "early-E"}} {
		got, err := store.NewOrderStore(reader).GetOrderByID(ctx, "1993176", pair[0], pair[1])
		require.NoError(t, err)
		if pair[0] == "early-O" {
			require.Nil(t, got, "O-only evidence is not materialized by an E-only payload")
			continue
		}
		require.NotNil(t, got)
		require.Equal(t, late.ID, got.ID)
		require.Equal(t, ref.IdentityID, got.IdentityID)
		require.Nil(t, got.SourceOrderID)
		require.Equal(t, "early-E", *got.SourceExecID)
	}
	ev := tradeEvent("early-T", "early-O", "", 10, 1, v1.Side_SIDE_BUY)
	ev.AccountID = "1993176"
	ev.Symbol = "X"
	added, err = fresh.applyTradeOutcome(ctx, ev)
	require.NoError(t, err)
	require.True(t, added)
	snapshot := t63R11PositionSource(t, reader)
	again, _ := t63R11Book(t, dsn)
	added, err = again.applyTradeOutcome(ctx, ev)
	require.NoError(t, err)
	require.False(t, added)
	require.False(t, again.hasRobot(robot))
	require.Equal(t, snapshot, t63R11PositionSource(t, reader))
}
func t63R11OrphanBook(t *testing.T, changed, newFact bool) {
	_, dsn, robot, position, _ := t63R11LegacyPosition(t, true)
	book, reader := t63R11Book(t, dsn)
	independent := book.Segment(uuid.NewString())
	independent.reconciled["closed-gate"] = false
	independent.reconciled["open-gate"] = true
	before := t63R11PositionSource(t, reader)
	ev := tradeEvent("orphan-T", "orphan-O", robot+":"+position+":BUY", 10, 1.25, v1.Side_SIDE_BUY)
	ev.AccountID = "1993176"
	ev.Symbol = "X"
	ev.TransactAt = time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	if changed {
		ev.Price = 11
	}
	if newFact {
		ev.TradeID = "new-orphan-T"
	}
	added, err := book.applyTradeOutcome(context.Background(), ev)
	if changed {
		require.Error(t, err)
	} else {
		require.NoError(t, err)
	}
	require.False(t, added)
	require.False(t, book.hasRobot(robot))
	require.Len(t, book.segments, 1)
	require.Equal(t, map[string]bool{"closed-gate": false, "open-gate": true}, independent.reconciled)
	require.Equal(t, before, t63R11PositionSource(t, reader))
}

type t63R11EOnlyPlacer struct {
	accountID string
	comment   string
	calls     int
}

func (p *t63R11EOnlyPlacer) PlaceOrderWithComment(_ context.Context, _ string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	p.calls++
	p.comment = comment
	return &orders.Order{Side: side, Symbol: symbol, Quantity: &decimalpb.Decimal{Value: size.String()}}, &orders.OrderState{ExecId: "placement-E", Status: orders.OrderStatus_ORDER_STATUS_NEW}, nil
}
func t63R11TypedPosition(t *testing.T) {
	_, dsn, robot, position, _ := t63R11LegacyPosition(t, false)
	ctx := context.Background()
	book, db := t63R11Book(t, dsn)
	run, err := store.NewRobotRunStore(db).AcquireRun(ctx, "1993176", robot, "", 0, time.Now().UTC())
	require.NoError(t, err)
	// Placement result относится к opening; open уже требует ранее привязанное evidence (T-65).
	_, err = db.Exec(`UPDATE finam_positions SET run_id=$1,status='opening' WHERE id=$2`, run.ID, position)
	require.NoError(t, err)
	placer := &t63R11EOnlyPlacer{accountID: "1993176"}
	exec, err := executor.NewExecutor(placer, store.NewOrderStore(db), zap.NewNop())
	require.NoError(t, err)
	request := &events.ExecutionRequest{AccountID: "1993176", RequestID: uuid.New(), PositionID: position, RobotID: robot, RunID: run.ID, Symbol: "X", Side: v1.Side_SIDE_BUY, Size: decimal.RequireFromString("1.25")}
	result, err := exec.Place(ctx, request)
	require.NoError(t, err)
	require.True(t, result.Success, result.Reason)
	require.Empty(t, result.OrderID)
	require.Empty(t, result.OrderRef.OrderID)
	require.Equal(t, "placement-E", result.OrderRef.ExecID)
	require.Equal(t, robot+":"+position+":BUY", placer.comment)
	seg := book.Segment(robot)
	seg.pending["X"] = pendingEntry{requestID: request.RequestID, positionID: position, intent: events.IntentOpen, side: v1.Side_SIDE_BUY}
	require.NoError(t, seg.HandleExecutionResult(ctx, result))
	fresh, reader := t63R11Book(t, dsn)
	before, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
	require.NoError(t, err)
	require.Nil(t, before.OpenOrderID)
	require.Equal(t, &result.OrderRef.IdentityID, before.OpenOrderIdentityID)
	require.NoError(t, fresh.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: "placement-O", ExecID: "order-stream-E", Status: orders.OrderStatus_ORDER_STATUS_NEW}))
	after, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
	require.NoError(t, err)
	require.Nil(t, after.OpenOrderID, "OrderId cannot be joined to an E-only placement by operation ExecId")
	require.Equal(t, before.OpenOrderIdentityID, after.OpenOrderIdentityID)
	payload, err := store.NewOrderStore(reader).GetOrderByID(ctx, "1993176", "placement-O", "")
	require.NoError(t, err)
	require.Nil(t, payload, "unknown OrderId without watermark is not materialized")
	payload, err = store.NewOrderStore(reader).GetOrderByID(ctx, "1993176", "", "placement-E")
	require.NoError(t, err)
	require.NotNil(t, payload)
	require.Nil(t, payload.SourceOrderID)
	require.Equal(t, "placement-E", *payload.SourceExecID)
	require.True(t, payload.Quantity.Equal(decimal.RequireFromString("1.25")))
	var count int
	require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_orders WHERE identity_id=$1`, result.OrderRef.IdentityID).Scan(&count))
	require.Equal(t, 1, count)
	require.Equal(t, 1, placer.calls)
}
func t63R11FinancialReplay(t *testing.T) {
	_, dsn, robot, position, _ := t63R11LegacyPosition(t, false)
	ctx := context.Background()
	book, db := t63R11Book(t, dsn)
	orderStore := store.NewOrderStore(db)
	refs := make([]types.OrderRef, 2)
	for i, side := range []string{"BUY", "SELL"} {
		oid, eid := "entry-O", "entry-E"
		if i == 1 {
			oid, eid = "exit-O", "exit-E"
		}
		o := &store.FinamOrder{AccountID: "1993176", OrderID: oid, ExecID: eid, RobotID: &robot, PositionID: position, Side: side, Symbol: "X", Quantity: decimal.RequireFromString("1.5"), FilledQuantity: decimal.RequireFromString("1.25")}
		ref, added, err := orderStore.CreateOrderRef(ctx, "1993176", o)
		require.NoError(t, err)
		require.True(t, added)
		refs[i] = ref
		for _, fill := range []string{"1.25", "1.5", "1.25"} {
			require.NoError(t, orderStore.UpdateOrderFilledQuantity(ctx, "1993176", "", eid, decimal.RequireFromString(fill)))
		}
		persisted, err := orderStore.GetOrderByID(ctx, "1993176", oid, "")
		require.NoError(t, err)
		require.True(t, persisted.FilledQuantity.Equal(decimal.RequireFromString("1.5")))
	}
	positions := store.NewPositionStore(db)
	require.NoError(t, positions.SetOpenOrderRef(ctx, "1993176", position, refs[0]))
	require.NoError(t, positions.SetCloseOrderRef(ctx, "1993176", position, refs[1]))
	_, err := db.Exec(`UPDATE finam_positions SET status='closed',signal_entry_price=100,signal_exit_price=120 WHERE id=$1`, position)
	require.NoError(t, err)
	evs := []*events.TradeEvent{
		tradeEvent("entry-T1", "entry-O", robot+":"+position+":BUY", 101, 1.25, v1.Side_SIDE_BUY),
		tradeEvent("entry-T2", "entry-O", robot+":"+position+":BUY", 107, 0.25, v1.Side_SIDE_BUY),
		tradeEvent("exit-T", "exit-O", robot+":"+position+":SELL", 122, 1.5, v1.Side_SIDE_SELL),
	}
	for _, ev := range evs {
		ev.AccountID = "1993176"
		ev.Symbol = "X"
		require.NoError(t, book.ApplyTrade(ctx, ev))
	}
	fresh, reader := t63R11Book(t, dsn)
	got, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
	require.NoError(t, err)
	require.NotNil(t, got.EntryFillPrice)
	require.InDelta(t, 102, *got.EntryFillPrice, 1e-9)
	require.NotNil(t, got.ExitFillPrice)
	require.InDelta(t, 122, *got.ExitFillPrice, 1e-9)
	require.NotNil(t, got.Profit)
	require.InDelta(t, 30, *got.Profit, 1e-9)
	require.InDelta(t, 2, *got.SlippageEntry, 1e-9)
	require.InDelta(t, 2, *got.SlippageExit, 1e-9)
	trades, err := store.NewTradeStore(reader).FindByPositionID(ctx, "1993176", position)
	require.NoError(t, err)
	require.Len(t, trades, 3)
	for _, tr := range trades {
		require.Equal(t, robot+":"+position+":"+tr.Side, tr.Comment)
	}
	// Canonical UUID сохраняет классификацию даже при другом представлении доказанного alias.
	original := computeTradeLens(got, trades)
	aliasTrades := make([]*store.FinamTrade, 0, len(trades))
	for _, tr := range trades {
		v := *tr
		if v.Side == "BUY" {
			v.OrderID = refs[0].ExecID
		} else {
			v.OrderID = refs[1].ExecID
		}
		aliasTrades = append(aliasTrades, &v)
	}
	require.Equal(t, original, computeTradeLens(got, aliasTrades))
	require.True(t, original.entryQty.Equal(decimal.RequireFromString("1.5")))
	require.True(t, original.exitQty.Equal(decimal.RequireFromString("1.5")))
	require.Zero(t, original.unclassifiedN)
	lens, err := fresh.Segment(robot).recalcPosition(ctx, position, false)
	require.NoError(t, err)
	require.Equal(t, original, lens)
	before := t63R11PositionSource(t, reader)
	replayBook, _ := t63R11Book(t, dsn)
	for _, ev := range evs {
		added, err := replayBook.applyTradeOutcome(ctx, ev)
		require.NoError(t, err)
		require.False(t, added)
	}
	require.False(t, replayBook.hasRobot(robot))
	require.Equal(t, before, t63R11PositionSource(t, reader))
}

func TestT63R11RunProvenance(t *testing.T) {
	t.Run("AC_DATA_007", func(t *testing.T) {
		for _, mode := range []string{"live_order", "live_trade", "recovery_known", "recovery_unknown", "live_unknown", "live_trade_unknown", "live_nil_run"} {
			t.Run(mode, func(t *testing.T) {
				fixture := t63R11AttributionDB(t, true)
				dsn, robot, position := fixture.dsn, fixture.robot, fixture.position
				ctx := context.Background()
				book, db := t63R11Book(t, dsn)
				runs := store.NewRobotRunStore(db)
				old, err := runs.AcquireRun(ctx, "1993176", robot, "", 0, time.Now().UTC())
				require.NoError(t, err)
				require.NoError(t, runs.FinishRun(ctx, "1993176", old.ID, store.RobotRunStopped, nil, nil, time.Now().UTC()))
				current, err := runs.AcquireRun(ctx, "1993176", robot, "", 0, time.Now().UTC())
				require.NoError(t, err)
				require.NotEqual(t, old.ID, current.ID)
				_, err = db.Exec(`UPDATE finam_positions SET run_id=$1 WHERE id=$2`, old.ID, position)
				require.NoError(t, err)
				status := "NEW"
				closeOrder := &store.FinamOrder{AccountID: "1993176", OrderID: "close-O", ExecID: "close-E", RobotID: &robot, RunID: &current.ID, PositionID: position, Symbol: "X", Side: "SELL", Status: &status, Quantity: decimal.NewFromInt(1)}
				known := mode != "recovery_unknown" && mode != "live_unknown" && mode != "live_trade_unknown"
				if mode == "live_nil_run" {
					closeOrder.RunID = nil
				}
				if known {
					_, added, err := store.NewOrderStore(db).CreateOrderRef(ctx, "1993176", closeOrder)
					require.NoError(t, err)
					require.True(t, added)
				}
				book, reader := t63R11Book(t, dsn)
				switch mode {
				case "live_order", "live_unknown", "live_nil_run":
					require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: closeOrder.OrderID, ExecID: closeOrder.ExecID, Comment: robot + ":" + position + ":SELL", Status: orders.OrderStatus_ORDER_STATUS_NEW}))
				case "live_trade", "live_trade_unknown":
					ev := tradeEvent("run-T", closeOrder.OrderID, "", 12, 1, v1.Side_SIDE_SELL)
					if !known {
						ev.Comment = robot + ":" + position + ":SELL"
					}
					ev.AccountID = "1993176"
					ev.Symbol = "X"
					added, err := book.applyTradeOutcome(ctx, ev)
					require.NoError(t, err)
					require.True(t, added)
					got, err := store.NewTradeStore(reader).FindByPositionID(ctx, "1993176", position)
					require.NoError(t, err)
					require.Len(t, got, 1)
					if known {
						require.Equal(t, &current.ID, got[0].RunID)
					} else {
						require.Nil(t, got[0].RunID)
					}
					snapshot := t63R11PositionSource(t, reader)
					replay, _ := t63R11Book(t, dsn)
					added, err = replay.applyTradeOutcome(ctx, ev)
					require.NoError(t, err)
					require.False(t, added)
					require.False(t, replay.hasRobot(robot))
					require.Equal(t, snapshot, t63R11PositionSource(t, reader))
				case "recovery_known":
					seg := book.Segment(robot)
					seg.SetRunID(current.ID)
					require.NoError(t, seg.RestorePositions(ctx, current.ID, "1993176", "X"))
				case "recovery_unknown":
					seg := book.Segment(robot)
					seg.SetRunID(current.ID)
					book.orders = &fakeOrders{orders: []BrokerOrder{{ID: closeOrder.OrderID, ExecID: closeOrder.ExecID, Comment: robot + ":" + position + ":SELL", Status: orders.OrderStatus_ORDER_STATUS_NEW}}}
					require.NoError(t, seg.RestorePositions(ctx, current.ID, "1993176", "X"))
				}
				got, err := store.NewOrderIdentityStore(reader).LookupKnownOrder(ctx, "1993176", closeOrder.OrderID, "")
				require.NoError(t, err)
				require.NotNil(t, got)
				if known && mode != "live_nil_run" {
					require.Equal(t, &current.ID, got.RunID)
				} else {
					require.Nil(t, got.RunID, "неизвестный run закрытия не равен opening или current run")
				}
				persisted, err := store.NewPositionStore(reader).GetPositionByID(ctx, "1993176", position)
				require.NoError(t, err)
				require.Equal(t, &old.ID, persisted.RunID)
				if mode != "live_trade" && mode != "live_trade_unknown" {
					require.Equal(t, &got.Ref.IdentityID, persisted.CloseOrderIdentityID)
				}
			})
		}
	})
}

// Матрица использует persisted parent/identity fixtures и настоящие live/recovery entrypoints.
type t63R11AttributionFixture struct {
	book                                            *PositionBook
	db                                              *sql.DB
	dsn, robot, otherRobot, position, otherPosition string
}

func t63R11AttributionDB(t *testing.T, early bool) t63R11AttributionFixture {
	t.Helper()
	db, dsn := t63R11PositionDB(t)
	t63R11PositionMigrate(t, dsn, "20261002000001")
	f := t63R11AttributionFixture{db: db, dsn: dsn, robot: uuid.NewString(), otherRobot: uuid.NewString(), position: uuid.NewString(), otherPosition: uuid.NewString()}
	for i, r := range []string{f.robot, f.otherRobot} {
		_, err := db.Exec(`INSERT INTO robots(id,account_id,name,strategy_type,symbol,exchange,status) VALUES($1,'1993176',$2,'test','X','test','stopped')`, r, fmt.Sprintf("attr-%d", i))
		require.NoError(t, err)
	}
	for i, p := range []string{f.position, f.otherPosition} {
		r := f.robot
		if i == 1 {
			r = f.otherRobot
		}
		_, err := db.Exec(`INSERT INTO finam_positions(id,account_id,robot_id,symbol,side,status,exchange,profit) VALUES($1,'1993176',$2,'X','BUY','open','test',777)`, p, r)
		require.NoError(t, err)
	}
	if !early {
		for i, o := range []string{"O1", "O2", "O-other"} {
			r, p := f.robot, f.position
			if i == 1 {
				r, p = f.otherRobot, f.otherPosition
			}
			_, _, err := store.NewOrderStore(db).CreateOrderRef(context.Background(), "1993176", &store.FinamOrder{OrderID: o, ExecID: o + "-E", RobotID: &r, PositionID: p, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(2), FilledQuantity: decimal.NewFromInt(1)})
			require.NoError(t, err)
		}
	}
	f.book, _ = t63R11Book(t, dsn)
	return f
}
func t63R11Memory(t *testing.T, b *PositionBook) string {
	t.Helper()
	type state struct {
		Positions map[string]*store.FinamPosition
		Gates     map[string]bool
		Pending   map[string]*store.FinamPosition
	}
	states := map[string]state{}
	b.mu.Lock()
	segs := make(map[string]*bookSegment, len(b.segments))
	for id, s := range b.segments {
		segs[id] = s
	}
	b.mu.Unlock()
	for id, s := range segs {
		s.segMu.Lock()
		states[id] = state{s.byPos, s.reconciled, s.pendingPos}
		data, err := json.Marshal(states)
		s.segMu.Unlock()
		require.NoError(t, err)
		_ = data
	}
	data, err := json.Marshal(states)
	require.NoError(t, err)
	return string(data)
}
func (f t63R11AttributionFixture) trade() *events.TradeEvent {
	ev := tradeEvent("trade-1", "O1", f.robot+":"+f.position+":BUY", 100, 1, v1.Side_SIDE_BUY)
	ev.AccountID = "1993176"
	ev.Symbol = "X"
	ev.TransactAt = time.Unix(100, 0).UTC()
	return ev
}
func t63R11RunTrade(b *PositionBook, ev *events.TradeEvent, recovery bool) error {
	if recovery {
		src := newFakeTradeSource()
		src.trades = []*events.TradeEvent{ev}
		b.SetTradesReader(src)
		return b.reconcileFromTradesOnce(context.Background(), b.accountID, src, nopTradeRecovery{})
	}
	return b.ApplyTrade(context.Background(), ev)
}

type t63R11LookupFailure struct {
	localOrders
	err   error
	calls int
}

func (s *t63R11LookupFailure) LookupKnownOrder(context.Context, string, string) (*store.KnownOrder, error) {
	s.calls++
	return nil, s.err
}

func TestT63R11Attribution(t *testing.T) {
	t.Run("AC_HAPPY_003", t63R11HappyScope)
	t.Run("AC_REC_003", t63R11RecoveryScope)
	t.Run("AC_HAPPY_004", func(t *testing.T) {
		f := t63R11AttributionDB(t, true)
		_, err := f.db.Exec(`UPDATE finam_positions SET status='opening' WHERE id=$1`, f.position)
		require.NoError(t, err)
		require.Empty(t, f.book.segments)
		ev := events.OrderStateEvent{AccountID: "1993176", OrderID: "early-O", ExecID: "early-E", Comment: f.robot + ":" + f.position + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(1)}
		require.NoError(t, f.book.ApplyOrderState(context.Background(), ev))
		p, err := f.book.positions.GetPositionByID(context.Background(), f.position)
		require.NoError(t, err)
		require.Equal(t, store.PositionStatusOpen, p.Status)
		require.NotNil(t, p.OpenOrderIdentityID)
		s := f.book.Segment(f.robot)
		require.Len(t, f.book.segments, 1)
		require.True(t, t63R12Gate(s, "X"))
		facade := NewRobotPositionFacade(f.book, nil, newSuccessExecutor(), f.robot, "attr", "1993176", zap.NewNop())
		require.Same(t, s, facade.seg)
		require.Len(t, f.book.segments, 1)
		before := t63R11PositionSource(t, f.db)
		require.NoError(t, f.book.ApplyOrderState(context.Background(), ev))
		require.Equal(t, before, t63R11PositionSource(t, f.db))
		require.Equal(t, f.position, facade.GetPosition("X").ID)
	})
	t.Run("AC_EDGE_005", func(t *testing.T) {
		seg, _ := newTestBook()
		p := seedHeldOpenUnreconciled(t, seg)
		local := seg.book.localOrders.(*fakeLocalOrders)
		local.addAttrOrder(p.ID, "O", "BUY", p.RobotID, 0)
		_, err := local.LookupKnownOrder(context.Background(), "O", "O-x")
		require.NoError(t, err)
		before := t63R11Memory(t, seg.book)
		ordersBefore, err := json.Marshal(local.orders)
		require.NoError(t, err)
		require.NoError(t, seg.book.ApplyOrderState(context.Background(), events.OrderStateEvent{AccountID: "account-1", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(2)}))
		require.Equal(t, before, t63R11Memory(t, seg.book))
		after, err := json.Marshal(local.orders)
		require.NoError(t, err)
		require.Equal(t, string(ordersBefore), string(after))
		require.NoError(t, seg.book.ApplyOrderState(context.Background(), events.OrderStateEvent{AccountID: "account-1", OrderID: "O", ExecID: "O-x", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(2)}))
		require.True(t, t63R12Gate(seg, p.Symbol))
		require.True(t, local.orders[p.ID][0].FilledQuantity.Equal(decimal.NewFromInt(2)))
	})
	t.Run("AC_DATA_013", func(t *testing.T) {
		f := t63R11AttributionDB(t, false)
		ev := f.trade()
		require.NoError(t, f.book.ApplyTrade(context.Background(), ev))
		_, err := f.db.Exec(`UPDATE finam_trades SET created_at=$1 WHERE account_id=$2 AND trade_id=$3`, time.Unix(1, 0).UTC(), ev.AccountID, ev.TradeID)
		require.NoError(t, err)
		plainBefore := t63R11PositionSource(t, f.db)
		ev.Size = decimal.RequireFromString("1.00")
		require.NoError(t, f.book.ApplyTrade(context.Background(), ev), "численно равный повтор прежнего raw alias проходит")
		require.Equal(t, plainBefore, t63R11PositionSource(t, f.db))
		// Второй исходный факт принимается публичным store с доказанной canonical identity без raw alias.
		// Это допустимый typed DTO; replay через book предъявляет broker O той же identity.
		known, err := store.NewOrderIdentityStore(f.db).LookupKnownOrder(context.Background(), "1993176", "O1", "")
		require.NoError(t, err)
		require.NotNil(t, known)
		ev.TradeID = "canonical-only-trade"
		outcome, err := store.NewTradeStore(f.db).InsertOutcome(context.Background(), "1993176", &store.FinamTrade{
			AccountID: "1993176", TradeID: ev.TradeID, OrderIdentityID: &known.Ref.IdentityID,
			PositionID: f.position, RobotID: &f.robot, Symbol: ev.Symbol, Side: "BUY", Comment: ev.Comment,
			Price: ev.Price, Size: ev.Size, TransactAt: ev.TransactAt,
		})
		require.NoError(t, err)
		require.Equal(t, store.TradeInserted, outcome)
		before := t63R11PositionSource(t, f.db)
		memory := t63R11Memory(t, f.book)
		ev.Size = decimal.RequireFromString("1.00")
		for _, fresh := range []bool{false, true} {
			b := f.book
			if fresh {
				b, _ = t63R11Book(t, f.dsn)
			}
			mem := t63R11Memory(t, b)
			for _, recovery := range []bool{false, true} {
				t.Run(fmt.Sprintf("fresh_%t_recovery_%t", fresh, recovery), func(t *testing.T) {
					replayErr := t63R11RunTrade(b, ev, recovery)
					require.Equal(t, mem, t63R11Memory(t, b))
					require.Equal(t, before, t63R11PositionSource(t, f.db))
					require.NoError(t, replayErr, "доказанная canonical identity не зависит от raw-представления")
				})
			}
		}
		require.Equal(t, memory, t63R11Memory(t, f.book))
		stored, err := store.NewTradeStore(f.db).FindByPositionID(context.Background(), "1993176", f.position)
		require.NoError(t, err)
		require.Len(t, stored, 2)
	})
	t.Run("AC_DATA_014", func(t *testing.T) {
		f := t63R11AttributionDB(t, false)
		original := f.trade()
		require.NoError(t, f.book.ApplyTrade(context.Background(), original))
		before := t63R11PositionSource(t, f.db)
		for _, field := range []string{"robot", "position", "canonical_order", "symbol", "side", "size", "price"} {
			for _, recovery := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s_recovery_%t", field, recovery), func(t *testing.T) {
					ev := *original
					switch field {
					case "robot":
						ev.Comment = f.otherRobot + ":" + f.position + ":BUY"
					case "position":
						ev.Comment = f.robot + ":" + f.otherPosition + ":BUY"
					case "canonical_order":
						ev.OrderID = "O2"
					case "symbol":
						ev.Symbol = "OTHER"
					case "side":
						ev.Side = v1.Side_SIDE_SELL
					case "size":
						ev.Size = decimal.NewFromInt(2)
					case "price":
						ev.Price = 101
					}
					for _, fresh := range []bool{false, true} {
						t.Run(fmt.Sprintf("fresh_%t", fresh), func(t *testing.T) {
							book := f.book
							if fresh {
								book, _ = t63R11Book(t, f.dsn)
							}
							memory := t63R11Memory(t, book)
							err := t63R11RunTrade(book, &ev, recovery)
							require.Error(t, err)
							require.True(t, errors.Is(err, types.ErrContentConflict) || errors.Is(err, types.ErrIdentityConflict), "%v", err)
							require.Equal(t, before, t63R11PositionSource(t, f.db))
							require.Equal(t, memory, t63R11Memory(t, book))
						})
					}
				})
			}
		}
		require.NoError(t, f.book.ApplyTrade(context.Background(), original))
		require.Equal(t, before, t63R11PositionSource(t, f.db))
	})
	for _, ac := range []string{"AC_ERR_006", "AC_ERR_007", "AC_ERR_008", "AC_SEC_006"} {
		t.Run(ac, func(t *testing.T) {
			f := t63R11AttributionDB(t, false)
			for _, existing := range []bool{false, true} {
				for _, path := range []string{"order", "trade", "recovery"} {
					variants := []string{"conflict"}
					if ac == "AC_SEC_006" {
						variants = []string{"foreign", "empty", "robot_position"}
					}
					for _, variant := range variants {
						t.Run(fmt.Sprintf("existing_%t_%s_%s", existing, path, variant), func(t *testing.T) {
							book, _ := t63R11Book(t, f.dsn)
							if existing {
								require.NoError(t, book.Segment(f.robot).LoadHeld(context.Background(), "X"))
								require.NoError(t, book.Segment(f.otherRobot).LoadHeld(context.Background(), "X"))
								if ac == "AC_ERR_008" {
									book.Segment(f.robot).markReconciled("X")
									require.True(t, t63R12Gate(book.Segment(f.robot), "X"))
								}
							}
							memory := t63R11Memory(t, book)
							before := t63R11PositionSource(t, f.db)
							ev := f.trade()
							expected := types.ErrIdentityConflict
							var lookup *t63R11LookupFailure
							eid := ""
							switch ac {
							case "AC_ERR_006":
								ev.Comment = f.otherRobot + ":" + f.otherPosition + ":BUY"
							case "AC_ERR_007":
								ev.OrderID = "O2"
							case "AC_ERR_008":
								expected = errors.New("identity database unavailable")
								lookup = &t63R11LookupFailure{localOrders: book.localOrders, err: expected}
								book.localOrders = lookup
							case "AC_SEC_006":
								switch variant {
								case "foreign":
									ev.AccountID = "account-B"
									expected = types.ErrOwnerMismatch
								case "empty":
									ev.AccountID = ""
									expected = types.ErrInvalidScope
								case "robot_position":
									ev.Comment = f.otherRobot + ":" + f.position + ":BUY"
								}
							}
							var err error
							if path == "order" {
								err = book.ApplyOrderState(context.Background(), events.OrderStateEvent{AccountID: ev.AccountID, OrderID: ev.OrderID, ExecID: eid, Comment: ev.Comment, Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(2)})
							} else {
								err = t63R11RunTrade(book, ev, path == "recovery")
							}
							if path == "recovery" && ac == "AC_SEC_006" && (variant == "empty" || variant == "foreign") {
								require.ErrorContains(t, err, "does not match book account")
							} else {
								require.ErrorIs(t, err, expected)
							}
							require.Equal(t, before, t63R11PositionSource(t, f.db))
							require.Equal(t, memory, t63R11Memory(t, book))
							if lookup != nil {
								require.Equal(t, 1, lookup.calls, "outage не повторяется как fallback")
								book.localOrders = lookup.localOrders
							}
						})
					}
				}
			}
			// Независимый согласованный факт не отклоняется вместе с конфликтующим.
			fresh, _ := t63R11Book(t, f.dsn)
			require.NoError(t, fresh.ApplyTrade(context.Background(), f.trade()))
		})
	}
}

func (p *t63R11EOnlyPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

// Перехват DTO делегирует настоящим production-компонентам.
type t63R11RiskCapture struct{ requests []risk_management.SizeRequest }

func (r *t63R11RiskCapture) ComputePositionSize(_ context.Context, req *risk_management.SizeRequest) (decimal.Decimal, error) {
	r.requests = append(r.requests, *req)
	return decimal.NewFromInt(4), nil
}

type t63R11RequestCapture struct {
	*executor.Executor
	requests []events.ExecutionRequest
}

func (e *t63R11RequestCapture) Place(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	e.requests = append(e.requests, *req)
	return e.Executor.Place(ctx, req)
}

type t63R11PlacerCapture struct {
	e2ePlacer
	accounts, comments []string
}

func (p *t63R11PlacerCapture) PlaceOrderWithComment(ctx context.Context, account string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	p.accounts = append(p.accounts, account)
	p.comments = append(p.comments, comment)
	return p.e2ePlacer.PlaceOrderWithComment(ctx, account, side, symbol, size, comment)
}
func t63R11HappyScope(t *testing.T) {
	for _, intent := range []string{"open", "close"} {
		t.Run(intent, func(t *testing.T) {
			f := t63R11AttributionDB(t, true)
			ctx := context.Background()
			_, err := f.db.Exec(`UPDATE finam_positions SET status='closed' WHERE robot_id=$1`, f.robot)
			require.NoError(t, err)
			run, err := store.NewRobotRunStore(f.db).AcquireRun(ctx, "1993176", f.robot, "", 0, time.Now().UTC())
			require.NoError(t, err)
			risk := &t63R11RiskCapture{}
			f.book.risk = risk
			placer := &t63R11PlacerCapture{e2ePlacer: e2ePlacer{accountID: "1993176"}}
			ex, err := executor.NewExecutor(placer, store.NewOrderStore(f.db), zap.NewNop())
			require.NoError(t, err)
			capture := &t63R11RequestCapture{Executor: ex}
			facade := NewRobotPositionFacade(f.book, nil, capture, f.robot, "attr", "1993176", zap.NewNop())
			facade.SetRunID(run.ID)
			facade.SetExchange("test")
			require.NoError(t, facade.onStrategySignal(ctx, e2eOpenSig(f.robot, "X", uuid.New(), 100)))
			require.Len(t, capture.requests, 1)
			require.Len(t, risk.requests, 1)
			require.Equal(t, "1993176", risk.requests[0].AccountID)
			require.Equal(t, f.robot, risk.requests[0].RobotID)
			req := capture.requests[0]
			if intent == "close" {
				require.NoError(t, f.book.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "1993176", OrderID: "o-SIDE_BUY-X", Comment: placer.comments[0], Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(4)}))
				saved, err := f.book.positions.GetPositionByID(ctx, req.PositionID)
				require.NoError(t, err)
				require.Equal(t, store.PositionStatusOpen, saved.Status)
				require.Equal(t, "1993176", saved.AccountID)
				capture.requests = nil
				placer.accounts = nil
				placer.comments = nil
				require.NoError(t, facade.onStrategySignal(ctx, e2eCloseSig(f.robot, saved.ID, "X", uuid.New(), 110)))
				require.Len(t, capture.requests, 1)
				req = capture.requests[0]
				require.Equal(t, saved.ID, req.PositionID)
				require.Len(t, risk.requests, 1, "close использует размер сохранённой позиции")
			}
			require.Equal(t, "1993176", f.book.accountID)
			require.Equal(t, "1993176", req.AccountID)
			require.Equal(t, f.robot, req.RobotID)
			require.Equal(t, []string{"1993176"}, placer.accounts)
			side := "BUY"
			if intent == "close" {
				side = "SELL"
			}
			require.Equal(t, []string{f.robot + ":" + req.PositionID + ":" + side}, placer.comments)
			_, err = uuid.Parse(req.PositionID)
			require.NoError(t, err)
			saved, err := f.book.positions.GetPositionByID(ctx, req.PositionID)
			require.NoError(t, err)
			require.Equal(t, "1993176", saved.AccountID)
			require.Equal(t, f.robot, saved.RobotID)
			rows, err := store.NewOrderStore(f.db).GetOrdersByPositionID(ctx, "1993176", saved.ID)
			require.NoError(t, err)
			found := 0
			for _, row := range rows {
				if row.Side == side {
					found++
					require.Equal(t, "1993176", row.AccountID)
					require.Equal(t, &f.robot, row.RobotID)
				}
			}
			require.Equal(t, 1, found)
		})
	}
}

type t63R11RecoverySource struct {
	account                      string
	orders                       []BrokerOrder
	trades                       []*events.TradeEvent
	orderRequests, tradeRequests []string
}

func (r *t63R11RecoverySource) GetOrders(_ context.Context, account string) ([]BrokerOrder, error) {
	r.orderRequests = append(r.orderRequests, account)
	if account != r.account {
		return nil, types.ErrOwnerMismatch
	}
	return r.orders, nil
}
func (r *t63R11RecoverySource) GetTrades(_ context.Context, account string) ([]*events.TradeEvent, error) {
	r.tradeRequests = append(r.tradeRequests, account)
	if account != r.account {
		return nil, types.ErrOwnerMismatch
	}
	return r.trades, nil
}
func t63R11RecoveryScope(t *testing.T) {
	for _, mode := range []string{"light", "heavy", "orders", "trades"} {
		t.Run(mode, func(t *testing.T) {
			f := t63R11AttributionDB(t, true)
			ctx := context.Background()
			robotB, positionB := uuid.NewString(), uuid.NewString()
			_, err := f.db.Exec(`INSERT INTO robots(id,account_id,name,strategy_type,symbol,exchange,status) VALUES($1,'B','attr-0','test','X','test','stopped')`, robotB)
			require.NoError(t, err)
			_, err = f.db.Exec(`INSERT INTO finam_positions(id,account_id,robot_id,symbol,side,status,exchange,size) VALUES($1,'B',$2,'X','BUY','open','test',1)`, positionB, robotB)
			require.NoError(t, err)
			_, err = f.db.Exec(`UPDATE finam_positions SET size=1 WHERE id=$1`, f.position)
			require.NoError(t, err)
			makeBook := func(account string) *PositionBook {
				b := NewPositionBook(account, BindPositionStore(account, store.NewPositionStore(f.db)), BindLocalOrders(account, store.NewOrderStore(f.db)), nil, testRisk(), nil, zap.NewNop())
				b.SetTradeStore(BindTradesStore(account, store.NewTradeStore(f.db)))
				return b
			}
			a, b := makeBook("1993176"), makeBook("B")
			makeSource := func(account, robot, position string) *t63R11RecoverySource {
				return &t63R11RecoverySource{account: account, orders: []BrokerOrder{{ID: "shared-O", ExecID: "shared-E", Comment: robot + ":" + position + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: observedFillInt(1)}}, trades: []*events.TradeEvent{{AccountID: account, TradeID: "shared-T", OrderID: "shared-O", Comment: robot + ":" + position + ":BUY", Symbol: "X", Side: v1.Side_SIDE_BUY, Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Unix(100, 0).UTC()}}}
			}
			for _, item := range []struct{ account, robot, position string }{{"1993176", f.robot, f.position}, {"B", robotB, positionB}} {
				ref, _, err := store.NewOrderStore(f.db).CreateOrderRef(ctx, item.account, &store.FinamOrder{AccountID: item.account, OrderID: "shared-O", ExecID: "shared-E", RobotID: &item.robot, PositionID: item.position, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(1), FilledQuantity: decimal.NewFromInt(1)})
				require.NoError(t, err)
				require.NoError(t, store.NewPositionStore(f.db).SetOpenOrderRef(ctx, item.account, item.position, ref))
			}
			sa, sb := a.Segment(f.robot), b.Segment(robotB)
			require.NoError(t, sa.LoadHeld(ctx, "X"))
			require.NoError(t, sb.LoadHeld(ctx, "X"))
			for generation := 0; generation < 2; generation++ {
				// Замена обоих transport clients сохраняет book и принадлежность подписки.
				sourceA, sourceB := makeSource("1993176", f.robot, f.position), makeSource("B", robotB, positionB)
				a.orders = sourceA
				b.orders = sourceB
				a.SetTradesReader(sourceA)
				b.SetTradesReader(sourceB)
				a.ResetAllGates()
				b.ResetAllGates()
				before := t63R11Memory(t, a)
				require.NoError(t, b.ReconcileFromOrders(ctx, "B"))
				require.True(t, t63R12Gate(sb, "X"))
				require.Equal(t, before, t63R11Memory(t, a))
				require.False(t, t63R12Gate(sa, "X"))
				switch mode {
				case "light":
					require.NoError(t, sa.LoadHeld(ctx, "X"))
					require.Empty(t, sourceA.orderRequests)
					require.Empty(t, sourceA.tradeRequests)
				case "heavy":
					require.NoError(t, sa.RestorePositions(ctx, "", "1993176", "X"))
					require.Equal(t, []string{"1993176"}, sourceA.orderRequests)
				case "orders":
					require.NoError(t, a.ReconcileFromOrders(ctx, "1993176"))
					require.Equal(t, []string{"1993176"}, sourceA.orderRequests)
					require.True(t, t63R12Gate(sa, "X"))
				case "trades":
					require.NoError(t, a.reconcileFromTradesOnce(ctx, "1993176", sourceA, nopTradeRecovery{}))
					require.Equal(t, []string{"1993176"}, sourceA.tradeRequests)
					rows, err := store.NewTradeStore(f.db).FindByPositionID(ctx, "1993176", f.position)
					require.NoError(t, err)
					require.Len(t, rows, 1)
					require.Equal(t, "1993176", rows[0].AccountID)
				}
				require.Equal(t, "1993176", a.accountID)
				require.Len(t, a.segments, 1)
				require.False(t, a.hasRobot(robotB))
				restored := sa.GetPosition("X")
				require.NotNil(t, restored)
				require.Equal(t, f.position, restored.ID)
				require.Equal(t, "1993176", restored.AccountID)
				require.Equal(t, positionB, sb.GetPosition("X").ID)
				require.Equal(t, "B", sb.GetPosition("X").AccountID)
				require.NotContains(t, t63R11Memory(t, a), positionB)
			}
		})
	}
}

func TestT63R11TradeDiagnostics(t *testing.T) {
	t.Run("AC_OBS_004", func(t *testing.T) {
		f := t63R11AttributionDB(t, false)
		original := f.trade()
		require.NoError(t, f.book.ApplyTrade(context.Background(), original))
		before := t63R11PositionSource(t, f.db)
		memory := t63R11Memory(t, f.book)
		for _, kind := range []string{"content_conflict", "identity_conflict"} {
			t.Run(kind, func(t *testing.T) {
				var output bytes.Buffer
				f.book.logger = zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&output), zapcore.DebugLevel))
				ev := *original
				if kind == "content_conflict" {
					ev.Price++
				} else {
					ev.Comment = f.otherRobot + ":" + f.position + ":BUY"
				}
				require.Error(t, f.book.ApplyTrade(context.Background(), &ev))
				require.Equal(t, before, t63R11PositionSource(t, f.db))
				require.Equal(t, memory, t63R11Memory(t, f.book))
				var entry map[string]any
				require.NoError(t, json.Unmarshal(bytes.TrimSpace(output.Bytes()), &entry))
				require.Equal(t, "error", entry["level"])
				require.Equal(t, kind, entry["reason"])
				require.Equal(t, ev.AccountID, entry["account"])
				require.Equal(t, ev.TradeID, entry["trade_id"])
				require.NotContains(t, output.String(), ev.Comment)
			})
		}
	})
}
