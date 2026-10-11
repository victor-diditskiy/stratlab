package position

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
	"go.uber.org/zap"
)

// Проверяет SQL границы raw → canonical identity → known trades → PositionBook.
func TestT53RawToSQLPositionBook(t *testing.T) {
	t.Parallel()
	st, db := setupDBTestDB(t)
	account := "t53-sql-" + uuid.NewString()
	cleanupPositionAccount(t, db, account)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	positions := store.NewPositionStore(db)
	orders := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	book := NewPositionBook(account, BindPositionStore(account, positions), BindLocalOrders(account, orders), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore(account, trades))
	rawDB := testdb.RawTradeDB(t)
	repo := store.NewRawTradeStore(rawDB)
	intake := raw_intake.NewService(repo, nil)
	resolver := attribution.NewLateResolver(attribution.NewAttributionService(repo, nil), book, book, nil)
	book.SetLateAttributionResolver(resolver)
	event := tradeEvent("entry", "sql-open", "", 0, 0, v1.Side_SIDE_BUY)
	event.AccountID = account
	event.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "100"}, Quantity: events.RawTradeNumber{Present: true, Text: "5"}}
	_, err := intake.Intake(ctx, account, event, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	applied, unresolved, err := resolver.ApplyStored(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.False(t, applied)
	require.True(t, unresolved)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_trades WHERE account_id=$1`, account).Scan(&count))
	require.Zero(t, count)
	robot, err := st.Robots.CreateOrGetByName(ctx, account, &store.Robot{Name: "raw-sql", StrategyType: "T53", Symbol: testSymbol, Status: store.RobotStatusRunning})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, account, robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	size := decimal.NewFromInt(5)
	p := &store.FinamPosition{RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpening, Exchange: "finam", Size: &size}
	require.NoError(t, positions.CreatePosition(ctx, account, p))
	openRef, err := orders.RecordEvidence(ctx, store.OrderEvidence{AccountID: account, OrderID: "sql-open", RobotID: &robot.ID, PositionID: p.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY", Filled: &size})
	require.NoError(t, err)
	applied, unresolved, err = resolver.ApplyStored(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.True(t, applied)
	require.False(t, unresolved)
	require.NoError(t, positions.MarkOpenRef(ctx, account, p.ID, openRef, time.Now().UTC()))
	closeRef, err := orders.RecordEvidence(ctx, store.OrderEvidence{AccountID: account, OrderID: "sql-close", RobotID: &robot.ID, PositionID: p.ID, RunID: &run.ID, Symbol: testSymbol, Side: "SELL", Filled: &size})
	require.NoError(t, err)
	require.NoError(t, positions.MarkClosingRef(ctx, account, p.ID, closeRef, time.Now().UTC()))
	require.NoError(t, positions.ClosePositionRef(ctx, account, p.ID, closeRef, time.Now().UTC()))
	event.TradeID, event.OrderID, event.Side = "exit", "sql-close", v1.Side_SIDE_SELL
	event.RawNumbers.Price.Text = "200"
	_, err = intake.Intake(ctx, account, event, store.RawSourceKindCatchUp, nil)
	require.NoError(t, err)
	applied, _, err = resolver.ApplyStored(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.True(t, applied)
	got, err := positions.GetPositionByID(ctx, account, p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.Profit)
	require.Equal(t, 500.0, *got.Profit)
	verifySQLExternalNoApply(ctx, t, account, repo, store.NewRawTradeDispositionStore(rawDB), book)
	verifySQLRawRefusal(ctx, t, account, repo, book)
	refused := accountTradeEvent(account, "external", "sql-open", "", 100, 5, v1.Side_SIDE_BUY)
	require.NoError(t, book.ApplyTrade(ctx, refused))
	restarted := attribution.NewLateResolver(attribution.NewAttributionService(store.NewRawTradeStore(rawDB), nil), book, book, nil)
	applied, _, err = restarted.ApplyStored(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.False(t, applied)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_trades WHERE account_id=$1`, account).Scan(&count))
	require.Equal(t, 2, count)
	got, err = positions.GetPositionByID(ctx, account, p.ID)
	require.NoError(t, err)
	require.Equal(t, 500.0, *got.Profit)
}

// External остаётся только в raw ledger; реальный book не получает исполнения.
func verifySQLExternalNoApply(ctx context.Context, t *testing.T, account string, repo *store.RawTradeStore, dispositions *store.RawTradeDispositionStore, book *PositionBook) {
	t.Helper()
	event := accountTradeEvent(account, "external", "unknown-order", "", 100, 5, v1.Side_SIDE_BUY)
	_, err := raw_intake.NewService(repo, nil).Intake(ctx, account, event, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	service := attribution.NewAttributionService(repo, nil)
	outcome, err := attribution.NewExternalDispositionService(service, dispositions, nil).ApplyDisposition(ctx, account, event.TradeID, attribution.DispositionInput{Source: "test", Actor: "operator", OccurredAt: time.Now().UTC(), Reason: "manual trade", DispositionKey: "external-confirmation"})
	require.NoError(t, err)
	require.Equal(t, attribution.ExternalApplied, outcome)
	applied, _, err := attribution.NewLateResolver(service, book, book, nil).ApplyStored(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.False(t, applied)
	fact, err := repo.GetRawTrade(ctx, account, event.TradeID)
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionExternal, fact.AttributionStatus)
}

// Внешний event не заменяет durable evidence; conflict и unresolved не обходятся прямым apply.
func verifySQLRawRefusal(ctx context.Context, t *testing.T, account string, repo *store.RawTradeStore, book *PositionBook) {
	t.Helper()
	for _, status := range []string{"unresolved", "conflict"} {
		event := accountTradeEvent(account, status, "missing-order", "", 100, 5, v1.Side_SIDE_BUY)
		_, err := raw_intake.NewService(repo, nil).Intake(ctx, account, event, store.RawSourceKindLive, nil)
		require.NoError(t, err)
		if status == "conflict" {
			_, err = attribution.NewAttributionService(repo, nil).MarkConflict(ctx, account, status, store.RawAttributionUnresolved, &attribution.Evidence{Source: attribution.EvidenceSourceOrderIdentity, ConflictReason: "test conflict"})
			require.NoError(t, err)
		}
		event.OrderID = "sql-open"
		err = book.ApplyTrade(ctx, event)
		if status == "conflict" {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
		fact, err := repo.GetRawTrade(ctx, account, status)
		require.NoError(t, err)
		require.Equal(t, status, string(fact.AttributionStatus))
	}
	missing := accountTradeEvent(account, "not-persisted", "sql-open", "", 100, 5, v1.Side_SIDE_BUY)
	require.Error(t, book.ApplyTrade(ctx, missing))
}
