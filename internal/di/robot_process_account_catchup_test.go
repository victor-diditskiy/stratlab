package di

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/account_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/account_reconciler"
)

type t50ProcessSources struct {
	mu          sync.Mutex
	account     string
	orderErr    error
	orderResult *orders.OrdersResponse
	tradeErr    error
	tradeResult []*events.TradeEvent
	orderCalls  atomic.Int32
	tradeCalls  atomic.Int32
}

func (s *t50ProcessSources) ValidateAccount(expected string) error {
	if expected != s.account {
		return errors.New("account mismatch")
	}
	return nil
}

func (s *t50ProcessSources) PlaceOrder(context.Context, v1.Side, string, int) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, errors.New("unexpected order placement in catch-up test")
}

func (s *t50ProcessSources) PlaceOrderWithComment(context.Context, string, v1.Side, string, decimal.Decimal, string) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, errors.New("unexpected order placement in catch-up test")
}

func (s *t50ProcessSources) GetOrders(context.Context, string) (*orders.OrdersResponse, error) {
	s.orderCalls.Add(1)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.orderErr != nil {
		return nil, s.orderErr
	}
	if s.orderResult == nil {
		return &orders.OrdersResponse{}, nil
	}
	return s.orderResult, nil
}

func (s *t50ProcessSources) GetTrades(_ context.Context, account string) ([]*events.TradeEvent, error) {
	s.tradeCalls.Add(1)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tradeErr != nil {
		return nil, s.tradeErr
	}
	if s.tradeResult == nil {
		return nil, nil
	}
	result := make([]*events.TradeEvent, 0, len(s.tradeResult))
	for _, event := range s.tradeResult {
		copy := *event
		if copy.AccountID == "" {
			copy.AccountID = account
		}
		result = append(result, &copy)
	}
	return result, nil
}

func (s *t50ProcessSources) setOrderResult(result *orders.OrdersResponse, err error) {
	s.mu.Lock()
	s.orderResult, s.orderErr = result, err
	s.mu.Unlock()
}

func (s *t50ProcessSources) setTradeResult(result []*events.TradeEvent, err error) {
	s.mu.Lock()
	s.tradeResult, s.tradeErr = result, err
	s.mu.Unlock()
}

func TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate(t *testing.T) {
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.Ping())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	account := "t50-process-" + uuid.NewString()
	sources := &t50ProcessSources{account: account}
	feeds := newTask65Feeds(account)
	deps := task65Dependencies(db, feeds)
	deps.OrderPlacer = sources
	deps.TradesReader = sources
	cfg := DefaultRobotProcessConfig()
	cfg.AccountID = account
	cfg.LogDir = t.TempDir()
	cfg.Graceful = time.Second
	proc, err := BuildRobotProcessWithDependencies(ctx, cfg, deps)
	require.NoError(t, err)
	proc.StopCancel = cancel
	t.Cleanup(func() {
		proc.Close(context.Background(), time.Second)
		_, _ = db.Exec(`DELETE FROM account_snapshots WHERE account_id=$1`, account)
		_, _ = db.Exec(`DELETE FROM account_events WHERE account_id=$1`, account)
	})

	identity := account_stream.GenerationIdentity{AuthGeneration: 4, TransportGeneration: 7, SubscriptionGeneration: 9}
	proc.SetAccountGenerationIdentity(identity)
	require.NoError(t, proc.Start(ctx))

	initial := proc.CatchUpAccount(ctx)
	require.Equal(t, account_reconciler.SourceApplied, initial.Orders.Status)
	require.Equal(t, account_reconciler.SourceIncomplete, initial.Trades.Status, "ограниченный GetTrades не доказывает coverage")
	require.False(t, initial.Successful())
	require.False(t, proc.AccountRecoveryReady(), "успешное чтение Account не подменяет incomplete catch-up")

	currentFrame := &account_stream.AccountFrame{
		State:    &account_stream.AccountState{Equity: decimal.NewFromInt(100)},
		Identity: identity, ReceivedAt: time.Now().UTC(),
	}
	feeds.account.events <- currentFrame
	require.Eventually(t, func() bool {
		read := proc.AccountReducer.ReadAccountState()
		return read.Fresh && read.Identity == identity && read.State.Equity.Equal(decimal.NewFromInt(100))
	}, time.Second, time.Millisecond)
	require.False(t, proc.AccountRecoveryReady(), "live Account apply ack не исправляет неполный исход Trade")

	sources.setOrderResult(nil, errors.New("orders read failed"))
	readFailure := proc.CatchUpAccount(ctx)
	require.Equal(t, account_reconciler.SourceReadFailed, readFailure.Orders.Status)
	require.Error(t, readFailure.Orders.Err)
	require.False(t, readFailure.Successful())

	sources.setOrderResult(&orders.OrdersResponse{Orders: []*orders.OrderState{{
		OrderId: "unattributed-order",
		Order:   &orders.Order{AccountId: account},
	}}}, nil)
	applyFailure := proc.CatchUpAccount(ctx)
	require.Equal(t, account_reconciler.SourceApplyFailed, applyFailure.Orders.Status)
	require.Error(t, applyFailure.Orders.Err)
	require.False(t, applyFailure.Successful())

	sources.setOrderResult(&orders.OrdersResponse{}, nil)
	sources.setTradeResult(nil, errors.New("trades read failed"))
	tradeReadFailure := proc.CatchUpAccount(ctx)
	require.Equal(t, account_reconciler.SourceApplied, tradeReadFailure.Orders.Status)
	require.Equal(t, account_reconciler.SourceReadFailed, tradeReadFailure.Trades.Status)
	require.False(t, tradeReadFailure.Successful())

	sources.setTradeResult([]*events.TradeEvent{{AccountID: "foreign-account", TradeID: "foreign-trade"}}, nil)
	tradeApplyFailure := proc.CatchUpAccount(ctx)
	require.Equal(t, account_reconciler.SourceApplyFailed, tradeApplyFailure.Trades.Status)
	require.Error(t, tradeApplyFailure.Trades.Err)
	require.False(t, tradeApplyFailure.Successful())
	require.False(t, proc.AccountRecoveryReady(), "ошибка источника не подтверждает readiness")

	current := proc.AccountReducer.ReadAccountState()
	newIdentity := account_stream.GenerationIdentity{AuthGeneration: 4, TransportGeneration: 7, SubscriptionGeneration: 10}
	proc.SetAccountGenerationIdentity(newIdentity)
	require.False(t, proc.AccountReducer.ReadAccountState().Fresh, "generation change invalidates prior freshness")
	feeds.account.events <- &account_stream.AccountFrame{State: current.State, Identity: identity, ReceivedAt: time.Now().UTC()}
	feeds.account.events <- &account_stream.AccountFrame{State: current.State, Identity: newIdentity, ReceivedAt: time.Now().UTC()}
	require.Eventually(t, func() bool {
		read := proc.AccountReducer.ReadAccountState()
		return read.Fresh && read.Identity == newIdentity && read.Version == current.Version && read.State.Equity.Equal(current.State.Equity)
	}, time.Second, time.Millisecond, "кадр текущего поколения восстанавливает freshness после reducer dedup")
	require.False(t, proc.AccountRecoveryReady(), "fresh Account frame не закрывает неполный source catch-up")
}

func TestT50RobotProcessConcurrentCatchUpConsumersShareSourceReads(t *testing.T) {
	identity := account_stream.GenerationIdentity{AuthGeneration: 3, TransportGeneration: 5, SubscriptionGeneration: 8}
	process := &RobotProcess{AccountID: "account-1"}
	process.SetAccountGenerationIdentity(identity)

	var orderCalls, tradeCalls atomic.Int32
	orderEntered := make(chan struct{}, 1)
	orderRelease := make(chan struct{})
	orders := func(ctx context.Context, _ string) account_reconciler.SourceOutcome {
		orderCalls.Add(1)
		select {
		case orderEntered <- struct{}{}:
		default:
		}
		select {
		case <-orderRelease:
			return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied}
		case <-ctx.Done():
			return account_reconciler.SourceOutcome{Status: account_reconciler.SourceCanceled, Err: ctx.Err()}
		}
	}
	trades := func(context.Context, string) account_reconciler.SourceOutcome {
		tradeCalls.Add(1)
		return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied}
	}
	process.AccountReconciler = account_reconciler.New(
		account_reconciler.Config{Timeout: time.Second, Attempts: 1},
		func(string) account_reconciler.GenerationIdentity {
			return toReconcileIdentity(process.currentAccountIdentity())
		},
		orders, trades,
	)

	firstResult := make(chan account_reconciler.Result, 1)
	go func() { firstResult <- process.CatchUpAccount(context.Background()) }()
	select {
	case <-orderEntered:
	case <-time.After(time.Second):
		t.Fatal("first process consumer did not enter Order source")
	}

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	secondResult := make(chan account_reconciler.Result, 1)
	secondStarted := make(chan struct{})
	go func() {
		close(secondStarted)
		secondResult <- process.CatchUpAccount(secondCtx)
	}()
	<-secondStarted
	cancelSecond()
	select {
	case result := <-secondResult:
		require.ErrorIs(t, result.Err, context.Canceled, "waiter may cancel without starting an independent source pass")
	case <-time.After(time.Second):
		t.Fatal("second process consumer did not leave the shared wait")
	}
	require.EqualValues(t, 1, orderCalls.Load(), "same process key must share the in-flight Order read")
	close(orderRelease)
	select {
	case result := <-firstResult:
		require.True(t, result.Successful())
	case <-time.After(time.Second):
		t.Fatal("first process consumer did not finish")
	}
	require.EqualValues(t, 1, orderCalls.Load())
	require.EqualValues(t, 1, tradeCalls.Load(), "same process key must share the in-flight Trade read")
}

func TestT50BulkCatchUpDoesNotResolveTargetedAttemptQuery(t *testing.T) {
	identity := account_stream.GenerationIdentity{AuthGeneration: 6, TransportGeneration: 8, SubscriptionGeneration: 11}
	process := &RobotProcess{AccountID: "account-targeted"}
	process.SetAccountGenerationIdentity(identity)

	bulkEntered := make(chan struct{}, 1)
	bulkRelease := make(chan struct{})
	process.AccountReconciler = account_reconciler.New(
		account_reconciler.Config{Timeout: time.Second, Attempts: 1},
		func(string) account_reconciler.GenerationIdentity {
			return toReconcileIdentity(process.currentAccountIdentity())
		},
		func(context.Context, string) account_reconciler.SourceOutcome {
			bulkEntered <- struct{}{}
			<-bulkRelease
			return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied}
		},
		func(context.Context, string) account_reconciler.SourceOutcome {
			return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied}
		},
	)

	type targetedResult struct {
		accountID string
		attemptID string
		coverage  string
		outcome   string
	}
	queryEntered := make(chan struct{}, 1)
	queryRelease := make(chan struct{})
	targetedResults := make(chan targetedResult, 1)
	go func() {
		queryEntered <- struct{}{}
		<-queryRelease
		targetedResults <- targetedResult{
			accountID: "account-targeted",
			attemptID: "attempt-42",
			coverage:  "exact-attempt-unproven",
			outcome:   "unknown",
		}
	}()
	<-queryEntered

	bulkResult := make(chan account_reconciler.Result, 1)
	go func() { bulkResult <- process.CatchUpAccount(context.Background()) }()
	select {
	case <-bulkEntered:
	case <-time.After(time.Second):
		t.Fatal("bulk catch-up did not start")
	}

	close(bulkRelease)
	select {
	case result := <-bulkResult:
		require.True(t, result.Successful())
	case <-time.After(time.Second):
		t.Fatal("bulk catch-up did not finish")
	}
	close(queryRelease)
	select {
	case result := <-targetedResults:
		require.Equal(t, "account-targeted", result.accountID)
		require.Equal(t, "attempt-42", result.attemptID)
		require.Equal(t, "exact-attempt-unproven", result.coverage)
		require.Equal(t, "unknown", result.outcome, "successful account-level bulk reads do not prove a specific placement attempt")
	case <-time.After(time.Second):
		t.Fatal("targeted attempt query did not finish")
	}
}
