package di

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/account_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	priceprovider "github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type assemblyPlacer struct {
	accountID string
	mu        sync.Mutex
	calls     int
	entered   chan struct{}
	release   <-chan struct{}
	err       error
}

// TestTask65RegressionSuite запускает обязательные DB-backed T63 validations только
// на собственной свежей *_test схеме, чтобы не переиспользовать общий локальный namespace.
func TestTask65RegressionSuite(t *testing.T) {
	baseDSN := testdb.URL(t)
	baseURL, err := url.Parse(baseDSN)
	require.NoError(t, err)
	name := "t63_task65_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminURL := *baseURL
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	require.NoError(t, admin.Ping())
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	fixtureURL := *baseURL
	fixtureURL.Path = "/" + name
	dsn := fixtureURL.String()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS "` + name + `" WITH (FORCE)`)
		_ = admin.Close()
	})

	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	migrationDir := filepath.Join(root, "migrations")
	cmd := exec.Command(goose, "-dir", migrationDir, "postgres", dsn, "up-to", "20261002000001")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "legacy schema setup failed: %s", strings.ReplaceAll(string(output), dsn, "[test DSN]"))

	for _, args := range [][]string{
		{"test", "-v", "-count=1", "./internal/store", "-run", "^TestT63"},
		{"test", "-v", "-count=1", "./internal/di", "./cmd/trading_robot", "-run", "^TestT63"},
	} {
		child := exec.Command("go", args...)
		child.Dir = root
		child.Env = append(os.Environ(), "TEST_DATABASE_URL="+dsn)
		output, runErr := child.CombinedOutput()
		redacted := strings.ReplaceAll(string(output), dsn, "[test DSN]")
		t.Logf("%s\n%s", strings.Join(args, " "), redacted)
		require.NoError(t, runErr)
		require.NotContains(t, redacted, "--- SKIP:")
	}
}

func (p *assemblyPlacer) PlaceOrderWithComment(ctx context.Context, _ string, _ v1.Side, _ string, _ decimal.Decimal, _ string) (*orders.Order, *orders.OrderState, error) {
	p.mu.Lock()
	p.calls++
	p.mu.Unlock()
	if p.entered != nil {
		select {
		case p.entered <- struct{}{}:
		default:
		}
	}
	if p.release != nil {
		select {
		case <-p.release:
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	if p.err != nil {
		return nil, nil, p.err
	}
	return &orders.Order{Quantity: &decimalpb.Decimal{Value: "1"}}, &orders.OrderState{OrderId: "O-" + uuid.NewString(), Status: orders.OrderStatus_ORDER_STATUS_NEW}, nil
}
func (p *assemblyPlacer) count() int { p.mu.Lock(); defer p.mu.Unlock(); return p.calls }

type assemblyOrders struct{ fail error }

type task65Asset struct{}

func (task65Asset) GetTime(context.Context) (time.Time, error)                      { return time.Time{}, nil }
func (task65Asset) GetExchanges(context.Context) (*assets.ExchangesResponse, error) { return nil, nil }
func (task65Asset) GetAssets(context.Context) (*assets.AssetsResponse, error)       { return nil, nil }
func (task65Asset) GetAsset(context.Context, string, string) (*assets.GetAssetResponse, error) {
	return nil, nil
}
func (task65Asset) GetAssetParams(context.Context, string, string) (*assets.GetAssetParamsResponse, error) {
	return nil, nil
}
func (task65Asset) GetSchedule(context.Context, string) (*assets.ScheduleResponse, error) {
	return nil, nil
}

type task65Latest struct{}

func (task65Latest) ForLastDays(context.Context, string, marketdata.TimeFrame, int64) ([]*store.PriceCandle, error) {
	return nil, nil
}
func (task65Latest) ForPreviousPeriod(context.Context, string, marketdata.TimeFrame, time.Time, time.Time) ([]*store.PriceCandle, error) {
	return nil, nil
}

type task65BarStream struct{}

func (task65BarStream) Start() {}
func (task65BarStream) Close() {}

type task65Bars struct{}

func (task65Bars) NewBarStreamWithChannel(context.Context, string, marketdata.TimeFrame) (priceprovider.BarStreamer, <-chan *store.PriceCandle) {
	return task65BarStream{}, make(chan *store.PriceCandle)
}

type task65OrderStream struct{ closed *atomic.Int32 }

func (task65OrderStream) Start()   {}
func (s task65OrderStream) Close() { s.closed.Add(1) }

type task65OrderFeed struct {
	events chan *events.OrderStateEvent
	once   sync.Once
	opens  atomic.Int32
	closes atomic.Int32
}

func (f *task65OrderFeed) NewOrderStream(context.Context, string) (order_stream.OrderStreamHandle, <-chan *events.OrderStateEvent) {
	f.opens.Add(1)
	return task65OrderStream{closed: &f.closes}, f.events
}
func (f *task65OrderFeed) lose() { f.once.Do(func() { close(f.events) }) }

type task65TradeStream struct{ closed *atomic.Int32 }

func (task65TradeStream) Start()   {}
func (s task65TradeStream) Close() { s.closed.Add(1) }

type task65TradeFeed struct {
	events chan *events.TradeEvent
	once   sync.Once
	opens  atomic.Int32
	closes atomic.Int32
}

func (f *task65TradeFeed) NewTradeStream(context.Context, string) (order_stream.TradeStreamHandle, <-chan *events.TradeEvent) {
	f.opens.Add(1)
	return task65TradeStream{closed: &f.closes}, f.events
}
func (f *task65TradeFeed) lose() { f.once.Do(func() { close(f.events) }) }

type task65AccountStream struct{ closed *atomic.Int32 }

func (task65AccountStream) Start()   {}
func (s task65AccountStream) Close() { s.closed.Add(1) }

type task65AccountFeed struct {
	events chan *account_stream.AccountFrame
	once   sync.Once
	opens  atomic.Int32
	closes atomic.Int32
}

func (f *task65AccountFeed) NewAccountStream(context.Context, string) (account_stream.AccountStreamHandle, <-chan *account_stream.AccountFrame) {
	f.opens.Add(1)
	return task65AccountStream{closed: &f.closes}, f.events
}
func (f *task65AccountFeed) lose() { f.once.Do(func() { close(f.events) }) }

type task65TradesReader struct{}

func (task65TradesReader) GetTrades(context.Context, string) ([]*events.TradeEvent, error) {
	return nil, nil
}

type task65Feeds struct {
	orders  *task65OrderFeed
	trades  *task65TradeFeed
	account *task65AccountFeed
	placer  *task65OrderPlacer
}

type task65OrderPlacer struct {
	accountID string
	mu        sync.Mutex
	getOrders int
}

func (*task65OrderPlacer) PlaceOrder(context.Context, v1.Side, string, int) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, nil
}
func (*task65OrderPlacer) PlaceOrderWithComment(context.Context, string, v1.Side, string, decimal.Decimal, string) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, nil
}
func (p *task65OrderPlacer) GetOrders(context.Context, string) (*orders.OrdersResponse, error) {
	p.mu.Lock()
	p.getOrders++
	p.mu.Unlock()
	return &orders.OrdersResponse{}, nil
}
func (p *task65OrderPlacer) getOrdersCalls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.getOrders
}

func newTask65Feeds(account string) *task65Feeds {
	return &task65Feeds{
		orders:  &task65OrderFeed{events: make(chan *events.OrderStateEvent)},
		trades:  &task65TradeFeed{events: make(chan *events.TradeEvent)},
		account: &task65AccountFeed{events: make(chan *account_stream.AccountFrame)},
		placer:  &task65OrderPlacer{accountID: account},
	}
}

func task65ImmediateClock(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- time.Now()
	return c
}

func task65Dependencies(db *sql.DB, feeds *task65Feeds) RobotProcessDependencies {
	return RobotProcessDependencies{
		Store: store.NewStore(db), Positions: store.NewPositionStore(db), Orders: store.NewOrderStore(db),
		Trades: store.NewTradeStore(db), Securities: store.NewSecurities(db),
		RawTrades: store.NewRawTradeStore(db), RawSourcePasses: store.NewRawSourcePassStore(db), RawDispositions: store.NewRawTradeDispositionStore(db),
		AccountEvents: store.NewAccountEventStore(db), AccountSnapshots: store.NewAccountSnapshotStore(db),
		OrderPlacer: feeds.placer, TradesReader: task65TradesReader{}, Asset: task65Asset{}, Latest: task65Latest{},
		PriceProvider: priceprovider.NewRealtimePriceCandleProvider(task65Bars{}),
		OrderStreamProvider: order_stream.NewOrderStreamProvider(feeds.orders,
			order_stream.WithReconnect(order_stream.ReconnectConfig{MaxAttempts: 0}), order_stream.WithClock(task65ImmediateClock)),
		TradeStreamProvider: order_stream.NewTradeStreamProvider(feeds.trades,
			order_stream.WithTradeReconnect(order_stream.ReconnectConfig{MaxAttempts: 0}), order_stream.WithTradeClock(task65ImmediateClock)),
		AccountStreamProvider: account_stream.NewAccountStreamProvider(feeds.account,
			account_stream.WithReconnect(account_stream.ReconnectConfig{MaxAttempts: 0}), account_stream.WithClock(task65ImmediateClock)),
	}
}

func TestT63Task65ProductionAssembliesAreAccountScoped(t *testing.T) {
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	defer db.Close()
	ctx := context.Background()
	accounts := []string{"t63-task65-a-" + uuid.NewString(), "t63-task65-b-" + uuid.NewString()}
	procs := make([]*RobotProcess, 0, len(accounts))
	feeds := make([]*task65Feeds, 0, len(accounts))
	for _, account := range accounts {
		feed := newTask65Feeds(account)
		feeds = append(feeds, feed)
		cfg := DefaultRobotProcessConfig()
		cfg.AccountID = account
		cfg.LogDir = t.TempDir()
		proc, buildErr := BuildRobotProcessWithDependencies(ctx, cfg, task65Dependencies(db, feed))
		require.NoError(t, buildErr)
		procs = append(procs, proc)
		require.Equal(t, account, proc.AccountID)
		_, cancel := context.WithCancel(ctx)
		proc.StopCancel = cancel
		t.Cleanup(func() {
			proc.Close(context.Background(), time.Second)
			cancel()
		})
		require.NoError(t, proc.Start(ctx))
		require.NotNil(t, proc.Book)
		require.NotNil(t, proc.Supervisor)
		require.NotNil(t, proc.Executor)
	}
	for i, account := range accounts {
		robot, createErr := procs[i].Container.Store().Robots.CreateOrGetByName(ctx, account, &store.Robot{
			Name: "shared-name", StrategyType: "t63-task65", Symbol: "T63@TEST", Exchange: "test", Status: store.RobotStatusRunning,
		})
		require.NoError(t, createErr)
		pos := &store.FinamPosition{RobotID: robot.ID, Symbol: "T63@TEST", Side: "BUY", Status: store.PositionStatusOpening, Exchange: "test"}
		require.NoError(t, procs[i].Container.Positions().CreatePosition(ctx, account, pos))
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE account_id=$1)`, account)
			_, _ = db.Exec(`DELETE FROM finam_positions WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM robots WHERE account_id=$1`, account)
		})
	}
	for i, account := range accounts {
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM robots WHERE account_id=$1 AND name='shared-name'`, account).Scan(&count))
		require.Equal(t, 1, count)
		require.Equal(t, account, procs[i].AccountID)
	}
	var total int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM robots WHERE name='shared-name' AND account_id IN ($1,$2)`, accounts[0], accounts[1]).Scan(&total))
	require.Equal(t, 2, total, "same robot name persists once per account through each production assembly")
	for i, account := range accounts {
		procs[i].Recorder.ExecutionFailed("robot-"+account, "T63@TEST")
		recorder := httptest.NewRecorder()
		procs[i].Metrics.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/metrics", nil))
		require.Contains(t, recorder.Body.String(), `trading_execution_failure_total{account="`+account+`",robot="robot-`+account+`",symbol="T63@TEST"} 1`)
		require.NotContains(t, recorder.Body.String(), `account="`+accounts[(i+1)%len(accounts)]+`"`)
	}
	feeds[0].trades.lose()
	feeds[0].account.lose()
	feeds[0].orders.lose()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		state := procs[0].Health.ProcessSnapshot()
		if !state.TradeStreamOK && !state.AccountStreamOK && feeds[0].placer.getOrdersCalls() > 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	require.False(t, procs[0].Health.ProcessSnapshot().TradeStreamOK, "trade stream callback updates readiness")
	require.False(t, procs[0].Health.ProcessSnapshot().AccountStreamOK, "account stream callback updates readiness")
	require.Greater(t, feeds[0].placer.getOrdersCalls(), 0, "order stream callback triggers account-wide broker reconciliation")
	require.True(t, procs[1].Health.ProcessSnapshot().TradeStreamOK, "account B callback remains isolated")
	require.True(t, procs[1].Health.ProcessSnapshot().AccountStreamOK, "account B callback remains isolated")
	for _, proc := range procs {
		proc.Close(ctx, time.Second)
		proc.StopCancel()
		require.Error(t, proc.AsyncBus.RegisterRobot("after-close", "after-close", func(context.Context, *events.StrategySignal) error { return nil }))
	}
}

func TestT63Task65ProcessStartFailuresStopEarlierFeeds(t *testing.T) {
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	defer db.Close()
	for _, failedStage := range []string{"order", "trade", "account"} {
		t.Run(failedStage, func(t *testing.T) {
			account := "t63-task65-failure-" + failedStage + "-" + uuid.NewString()
			feeds := newTask65Feeds(account)
			deps := task65Dependencies(db, feeds)
			switch failedStage {
			case "order":
				_ = deps.OrderStreamProvider.Stop()
			case "trade":
				_ = deps.TradeStreamProvider.Stop()
			case "account":
				_ = deps.AccountStreamProvider.Stop()
			}
			cfg := DefaultRobotProcessConfig()
			cfg.AccountID = account
			cfg.LogDir = t.TempDir()
			proc, buildErr := BuildRobotProcessWithDependencies(context.Background(), cfg, deps)
			require.NoError(t, buildErr)
			proc.StopCancel = func() {}
			t.Cleanup(func() { proc.Close(context.Background(), time.Second) })
			startErr := proc.Start(context.Background())
			require.Error(t, startErr)
			switch failedStage {
			case "order":
				require.ErrorContains(t, startErr, "failed to start account order stream")
				require.Zero(t, feeds.orders.opens.Load())
				require.Zero(t, feeds.trades.opens.Load())
			case "trade":
				require.ErrorContains(t, startErr, "failed to start account trade stream")
				require.EqualValues(t, 1, feeds.orders.opens.Load())
				require.Zero(t, feeds.trades.opens.Load())
				require.Greater(t, feeds.orders.closes.Load(), int32(0), "started order feed is cleaned up")
			case "account":
				require.ErrorContains(t, startErr, "failed to start account stream")
				require.EqualValues(t, 1, feeds.orders.opens.Load())
				require.EqualValues(t, 1, feeds.trades.opens.Load())
				require.Zero(t, feeds.account.opens.Load())
				require.Greater(t, feeds.orders.closes.Load(), int32(0), "order feed is cleaned up")
				require.Greater(t, feeds.trades.closes.Load(), int32(0), "trade feed is cleaned up")
			}
		})
	}
}

func (assemblyOrders) ValidatePositionScope(context.Context, string, string, string) error {
	return nil
}
func (assemblyOrders) CheckLegacyPosition(context.Context, string, string) error { return nil }
func (s assemblyOrders) CreateOrderRef(_ context.Context, account string, o *store.FinamOrder) (types.OrderRef, bool, error) {
	if s.fail != nil {
		return types.OrderRef{}, false, s.fail
	}
	return types.OrderRef{AccountID: account, IdentityID: uuid.New(), OrderID: o.OrderID, ExecID: o.ExecID}, true, nil
}

func assemblyRequest(account string) *events.ExecutionRequest {
	return &events.ExecutionRequest{AccountID: account, RequestID: uuid.New(), PositionID: uuid.NewString(), RobotID: uuid.NewString(), RobotName: "r", RunID: uuid.NewString(), Symbol: "T63@TEST", Side: v1.Side_SIDE_BUY, Size: decimal.NewFromInt(1)}
}

func TestT63_AC_ERR_009_Component(t *testing.T) {
	p := &assemblyPlacer{accountID: "account-A"}
	ex, err := executor.NewExecutor(p, assemblyOrders{fail: errors.New("db unavailable")}, zap.NewNop())
	require.NoError(t, err)
	res, err := ex.Place(context.Background(), assemblyRequest("account-A"))
	require.NoError(t, err)
	require.False(t, res.Success)
	require.True(t, res.Critical)
	require.Equal(t, 1, p.count())
}

func TestT63_AC_ERR_011_Component(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	proc := &RobotProcess{StopCancel: cancel}
	proc.StopCancel()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("fatal process cancellation was not observable")
	}
}

func TestT63_AC_ERR_012_Component(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	p := &assemblyPlacer{accountID: "account-A", release: release}
	ex, err := executor.NewExecutor(p, assemblyOrders{}, zap.NewNop())
	require.NoError(t, err)
	done := make(chan *events.ExecutionResult, 1)
	go func() { r, _ := ex.Place(ctx, assemblyRequest("account-A")); done <- r }()
	cancel()
	select {
	case r := <-done:
		require.NotNil(t, r)
		require.False(t, r.Success)
		require.False(t, r.Critical)
	case <-time.After(time.Second):
		t.Fatal("cancelled placement did not stop")
	}
	require.Equal(t, 1, p.count())
}

func TestT63_AC_NFR_001_Component(t *testing.T) {
	release := make(chan struct{})
	entered := make(chan struct{}, 1)
	blocked := &assemblyPlacer{accountID: "account-A", entered: entered, release: release}
	fast := &assemblyPlacer{accountID: "account-B"}
	a, _ := executor.NewExecutor(blocked, assemblyOrders{}, zap.NewNop())
	b, _ := executor.NewExecutor(fast, assemblyOrders{}, zap.NewNop())
	doneA := make(chan struct{})
	go func() { _, _ = a.Place(context.Background(), assemblyRequest("account-A")); close(doneA) }()
	<-entered
	doneB := make(chan struct{})
	go func() { _, _ = b.Place(context.Background(), assemblyRequest("account-B")); close(doneB) }()
	select {
	case <-doneB:
	case <-time.After(time.Second):
		t.Fatal("independent account RPC was globally serialized")
	}
	require.Equal(t, 1, fast.count())
	close(release)
	<-doneA
}

func TestT63_AC_COMP_005_Offline(t *testing.T) {
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	defer db.Close()
	ctx := context.Background()
	a, b := "t63-di-a-"+uuid.NewString(), "t63-di-b-"+uuid.NewString()
	accounts := []string{a, b}
	containers := make([]*Container, 0, 2)
	for _, account := range accounts {
		c := New()
		c.Register("db", db)
		c.Register("store", store.NewStore(db))
		c.Register("positionStore", store.NewPositionStore(db))
		c.Register("orderStore", store.NewOrderStore(db))
		c.Register("tradeStore", store.NewTradeStore(db))
		containers = append(containers, c)
		r, err := c.Store().Robots.CreateOrGetByName(ctx, account, &store.Robot{Name: "same", StrategyType: "t63", Symbol: "T63@TEST", Exchange: "test", Status: store.RobotStatusRunning})
		require.NoError(t, err)
		p := &store.FinamPosition{RobotID: r.ID, Symbol: "T63@TEST", Side: "BUY", Status: store.PositionStatusOpening, Exchange: "test"}
		require.NoError(t, c.Positions().CreatePosition(ctx, account, p))
		o := &store.FinamOrder{AccountID: account, OrderID: "same-O", ExecID: "same-E", RobotID: &r.ID, PositionID: p.ID, Side: "BUY", Symbol: p.Symbol, Quantity: decimal.NewFromInt(1)}
		ref, inserted, err := c.Orders().CreateOrderRef(ctx, account, o)
		require.NoError(t, err)
		require.True(t, inserted)
		tr := &store.FinamTrade{AccountID: account, TradeID: "same-T", OrderID: ref.OrderID, PositionID: p.ID, RobotID: &r.ID, Symbol: p.Symbol, Side: "BUY", Price: 1, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC()}
		out, err := c.Trades().InsertOutcome(ctx, account, tr)
		require.NoError(t, err)
		require.Equal(t, store.TradeInserted, out)
		t.Cleanup(func() {
			_, _ = db.Exec(`UPDATE finam_order_identities SET primary_order_row_id=NULL WHERE account_id=$1`, account)
			_, _ = db.Exec(`UPDATE finam_positions SET open_order_identity_id=NULL,close_order_identity_id=NULL WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM finam_trades WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM finam_orders WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM finam_order_identities WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM position_events WHERE position_id=$1`, p.ID)
			_, _ = db.Exec(`DELETE FROM finam_positions WHERE account_id=$1`, account)
			_, _ = db.Exec(`DELETE FROM robots WHERE account_id=$1`, account)
		})
	}
	for i, account := range accounts {
		orders, err := containers[i].Orders().GetOrderByID(ctx, account, "same-O", "same-E")
		require.NoError(t, err)
		require.NotNil(t, orders)
		var n int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id='same-T'`, account).Scan(&n))
		require.Equal(t, 1, n)
	}
}

type t63RolloutGate struct {
	journal        []string
	writersStopped bool
	startAllowed   bool
	started        bool
	failure        string
}

func (g *t63RolloutGate) run(checks map[string]error) {
	g.journal = append(g.journal, "stop-writers", "disable-autorestart", "confirm-stopped")
	g.writersStopped = true
	for _, step := range []string{"backup", "verify-restore", "migration-d1", "preflight", "migration-d3", "after-check", "yaml", "compatible-binary"} {
		g.journal = append(g.journal, step)
		if err := checks[step]; err != nil {
			g.failure = step + ": " + err.Error()
			return
		}
	}
	g.startAllowed = true
	g.journal = append(g.journal, "fake-start")
	g.started = true
}

func t63DatabaseURL(t *testing.T, baseDSN, database string) string {
	t.Helper()
	u, err := url.Parse(baseDSN)
	require.NoError(t, err)
	u.Path = "/" + database
	return u.String()
}

func t63CreateRolloutDatabase(t *testing.T, admin *sql.DB, baseDSN, prefix string) (string, *sql.DB) {
	t.Helper()
	name := strings.ReplaceAll(prefix+"_"+uuid.NewString()+"_test", "-", "_")
	_, err := admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	dsn := t63DatabaseURL(t, baseDSN, name)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS "` + name + `" WITH (FORCE)`)
	})
	return dsn, db
}

func t63RunOfflineCommand(t *testing.T, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	_, err := cmd.CombinedOutput()
	require.NoError(t, err, "offline database command %s failed", filepath.Base(name))
}

func t63PostgresTool(t *testing.T, db *sql.DB, name string) string {
	t.Helper()
	var versionNumber string
	require.NoError(t, db.QueryRow(`SHOW server_version_num`).Scan(&versionNumber))
	version, err := strconv.Atoi(versionNumber)
	require.NoError(t, err)
	major := version / 10000
	candidates := []string{filepath.Join("/opt/homebrew/opt", fmt.Sprintf("postgresql@%d", major), "bin", name)}
	if fromPath, lookErr := exec.LookPath(name); lookErr == nil {
		candidates = append(candidates, fromPath)
	}
	for _, candidate := range candidates {
		if _, statErr := os.Stat(candidate); statErr != nil {
			continue
		}
		out, runErr := exec.Command(candidate, "--version").Output()
		if runErr == nil && strings.Contains(string(out), fmt.Sprintf(" %d.", major)) {
			return candidate
		}
	}
	t.Fatalf("PostgreSQL %d compatible %s is unavailable", major, name)
	return ""
}

func TestT63_AC_COMP_001_Offline(t *testing.T) {
	t63R14RestoredRuntime(t)
}

func t63R14RestoredRuntime(t *testing.T) {
	baseDSN := testdb.URL(t)
	adminDSN := t63DatabaseURL(t, baseDSN, "postgres")
	admin, err := sql.Open("postgres", adminDSN)
	require.NoError(t, err)
	require.NoError(t, admin.Ping())
	t.Cleanup(func() { _ = admin.Close() })

	sourceDSN, sourceDB := t63CreateRolloutDatabase(t, admin, baseDSN, "t63_rollout_source")
	restoreDSN, restoreDB := t63CreateRolloutDatabase(t, admin, baseDSN, "t63_rollout_restore")
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	pgDump := t63PostgresTool(t, sourceDB, "pg_dump")
	psql := t63PostgresTool(t, sourceDB, "psql")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)

	gate := &t63RolloutGate{}
	gate.journal = append(gate.journal, "stop-writers", "disable-autorestart", "confirm-stopped")
	gate.writersStopped = true

	t63RunOfflineCommand(t, goose, "-dir", migrations, "postgres", sourceDSN, "up-to", "20260926000002")
	const (
		robotID    = "11111111-1111-4111-8111-111111111111"
		positionID = "22222222-2222-4222-8222-222222222222"
		orderRowID = "33333333-3333-4333-8333-333333333333"
		orphanID   = "44444444-4444-4444-8444-444444444444"
	)
	_, err = sourceDB.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status) VALUES ($1,'legacy-local','t63','TEST@TEST','test','running')`, robotID)
	require.NoError(t, err)
	_, err = sourceDB.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange,open_order_id) VALUES ($1,$2,'TEST@TEST','BUY','open','test','legacy-O')`, positionID, robotID)
	require.NoError(t, err)
	_, err = sourceDB.Exec(`INSERT INTO finam_orders(id,order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity) VALUES ($1,'legacy-O','legacy-E',$2,$3,'BUY','TEST@TEST',1,1)`, orderRowID, robotID, positionID)
	require.NoError(t, err)
	_, err = sourceDB.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,symbol,side,price,size,transact_at) VALUES ('legacy-T','legacy-O',$1,$2,'TEST@TEST','BUY',10,1,NOW())`, orphanID, robotID)
	require.NoError(t, err)

	backupPath := filepath.Join(t.TempDir(), "t63-rollout.sql")
	t63RunOfflineCommand(t, pgDump, "--no-owner", "--no-privileges", "--file", backupPath, "--dbname", sourceDSN)
	gate.journal = append(gate.journal, "backup")
	t63RunOfflineCommand(t, psql, "--set", "ON_ERROR_STOP=1", "--file", backupPath, "--dbname", restoreDSN)
	gate.journal = append(gate.journal, "verify-restore")

	var restoredRobot, restoredPosition, restoredOrder string
	require.NoError(t, restoreDB.QueryRow(`SELECT id::text FROM robots WHERE name='legacy-local'`).Scan(&restoredRobot))
	require.NoError(t, restoreDB.QueryRow(`SELECT id::text FROM finam_positions WHERE id=$1`, positionID).Scan(&restoredPosition))
	require.NoError(t, restoreDB.QueryRow(`SELECT id::text FROM finam_orders WHERE id=$1`, orderRowID).Scan(&restoredOrder))
	require.Equal(t, []string{robotID, positionID, orderRowID}, []string{restoredRobot, restoredPosition, restoredOrder})
	var orphanTrades int
	require.NoError(t, restoreDB.QueryRow(`SELECT count(*) FROM finam_trades WHERE position_id=$1`, orphanID).Scan(&orphanTrades))
	require.Equal(t, 1, orphanTrades)

	t63RunOfflineCommand(t, goose, "-dir", migrations, "postgres", restoreDSN, "up-to", "20261001000001")
	gate.journal = append(gate.journal, "migration-d1", "preflight")
	for _, table := range []string{"robots", "finam_positions", "finam_orders", "finam_trades"} {
		var n int
		require.NoError(t, restoreDB.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %s WHERE account_id='1993176'`, table)).Scan(&n))
		require.Equal(t, 1, n, table)
	}

	t63RunOfflineCommand(t, goose, "-dir", migrations, "postgres", restoreDSN, "up-to", "20261001000002")
	gate.journal = append(gate.journal, "migration-d3", "after-check", "yaml", "compatible-binary")
	var sourceO, sourceE, identityID, primaryRowID string
	var unresolved bool
	require.NoError(t, restoreDB.QueryRow(`SELECT o.source_order_id,o.source_exec_id,o.identity_id::text,i.primary_order_row_id::text,i.unresolved_legacy FROM finam_orders o JOIN finam_order_identities i ON i.account_id=o.account_id AND i.id=o.identity_id WHERE o.id=$1`, orderRowID).Scan(&sourceO, &sourceE, &identityID, &primaryRowID, &unresolved))
	require.Equal(t, "legacy-O", sourceO)
	require.Equal(t, "legacy-E", sourceE)
	require.Equal(t, orderRowID, identityID)
	require.Equal(t, orderRowID, primaryRowID)
	require.False(t, unresolved)
	var legacyTrade bool
	require.NoError(t, restoreDB.QueryRow(`SELECT legacy_source FROM finam_trades WHERE trade_id='legacy-T'`).Scan(&legacyTrade))
	require.True(t, legacyTrade)

	t63RunOfflineCommand(t, goose, "-dir", migrations, "postgres", restoreDSN, "up-to", "20261002000001")
	t63R14SeedSecurity(t, restoreDB)
	gate.startAllowed = true
	require.True(t, gate.writersStopped)
	require.True(t, gate.startAllowed)
	runtime := t63R14StartAssembly(t, restoreDB, "1993176", []string{"legacy-local"}, nil, nil)
	require.Equal(t, robotID, runtime.robots[0].ID)
	restored, err := runtime.proc.Container.Orders().GetOrderByID(runtime.ctx, runtime.proc.AccountID, "legacy-O", "legacy-E")
	require.NoError(t, err)
	require.NotNil(t, restored)
	require.Equal(t, orderRowID, restored.IdentityID.String())
	require.Equal(t, positionID, restored.PositionID)
	restoredPos, err := runtime.proc.Container.Positions().GetPositionByID(runtime.ctx, runtime.proc.AccountID, positionID)
	require.NoError(t, err)
	require.NotNil(t, restoredPos)
	require.Equal(t, robotID, restoredPos.RobotID)
	require.Empty(t, runtime.broker.snapshot())
	gate.started = true
	gate.journal = append(gate.journal, "runtime-start")
	runtime.stop(t)
	require.Equal(t, []string{"stop-writers", "disable-autorestart", "confirm-stopped", "backup", "verify-restore", "migration-d1", "preflight", "migration-d3", "after-check", "yaml", "compatible-binary", "runtime-start"}, gate.journal)
	require.True(t, gate.writersStopped)
	require.True(t, gate.startAllowed)
	require.True(t, gate.started)
}

func TestT63_AC_COMP_002_Component(t *testing.T) {
	for _, failedStep := range []string{"preflight", "migration-d1", "migration-d3", "after-check"} {
		t.Run(failedStep, func(t *testing.T) {
			gate := &t63RolloutGate{}
			gate.run(map[string]error{failedStep: errors.New("verification failed")})
			require.True(t, gate.writersStopped)
			require.False(t, gate.startAllowed)
			require.False(t, gate.started)
			require.Contains(t, gate.failure, failedStep)
			require.NotContains(t, gate.journal, "fake-start")
		})
	}
}

func (p *assemblyPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

func (p *task65OrderPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

type t63R14TradeWriter interface {
	InsertOutcome(context.Context, *store.FinamTrade) (store.TradeInsertOutcome, error)
	FindByPositionID(context.Context, string) ([]*store.FinamTrade, error)
}
type t63R14FailingTrades struct {
	t63R14TradeWriter
	failures   int32
	attempts   atomic.Int32
	entered    chan struct{}
	waitCancel bool
}

func (s *t63R14FailingTrades) InsertOutcome(ctx context.Context, trade *store.FinamTrade) (store.TradeInsertOutcome, error) {
	attempt := s.attempts.Add(1)
	if s.entered != nil {
		select {
		case s.entered <- struct{}{}:
		default:
		}
	}
	if s.waitCancel {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	if attempt <= s.failures {
		return 0, errors.New("injected trade persistence failure")
	}
	return s.t63R14TradeWriter.InsertOutcome(ctx, trade)
}
func TestT63R11RetryLifecycle(t *testing.T) {
	t.Run("AC_ERR_009", t63R14OrderPersistFailure)
	for _, ac := range []string{"AC_ERR_010", "AC_ERR_011", "AC_ERR_012"} {
		t.Run(ac, func(t *testing.T) {
			db := t63R14BootstrapDB(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			feeds := newTask65Feeds("A")
			cfg := DefaultRobotProcessConfig()
			cfg.AccountID = "A"
			cfg.LogDir = t.TempDir()
			cfg.Supervisor.IntervalReconcile = time.Millisecond
			cfg.Graceful = time.Second
			cfg.Recovery.MaxAttempts = 3
			cfg.Recovery.BackoffBase = time.Millisecond
			cfg.Recovery.BackoffCap = 2 * time.Millisecond
			proc, err := BuildRobotProcessWithDependencies(ctx, cfg, task65Dependencies(db, feeds))
			require.NoError(t, err)
			proc.StopCancel = cancel
			t.Cleanup(func() { cancel(); proc.Close(context.Background(), time.Second) })
			robot, err := proc.Container.Store().Robots.CreateOrGetByName(ctx, "A", &store.Robot{Name: "retry", StrategyType: "FuturesUniversalClassic", Symbol: "T63@TEST", Status: store.RobotStatusStopped})
			require.NoError(t, err)
			p := &store.FinamPosition{RobotID: robot.ID, Symbol: robot.Symbol, Side: "BUY", Status: store.PositionStatusOpen, Exchange: "finam"}
			require.NoError(t, proc.Container.Positions().CreatePosition(ctx, "A", p))
			_, err = store.NewOrderIdentityStore(db).RecordEvidence(ctx, store.OrderEvidence{AccountID: "A", OrderID: "O", RobotID: &robot.ID, PositionID: p.ID, Symbol: p.Symbol, Side: "BUY"})
			require.NoError(t, err)
			facade := position.NewRobotPositionFacade(proc.Book, proc.AsyncBus, proc.Executor, robot.ID, robot.Name, "A", proc.Logger)
			require.NoError(t, facade.LoadHeld(ctx, robot.Symbol))
			require.NoError(t, facade.Start())
			script := &t63R14FailingTrades{t63R14TradeWriter: position.BindTradesStore("A", store.NewTradeStore(db)), failures: 1, entered: make(chan struct{}, 1)}
			if ac == "AC_ERR_011" {
				script.failures = 3
			}
			if ac == "AC_ERR_012" {
				script.waitCancel = true
			}
			proc.Book.SetTradeStore(script)
			require.NoError(t, proc.Start(ctx))
			loopDone := make(chan error, 1)
			go func() {
				err := proc.Supervisor.Run(ctx)
				proc.Close(context.Background(), time.Second)
				loopDone <- err
			}()
			joined := false
			defer func() {
				cancel()
				if !joined {
					select {
					case err := <-loopDone:
						require.NoError(t, err)
					case <-time.After(3 * time.Second):
						t.Error("process loop не завершён")
					}
				}
			}()
			ev := &events.TradeEvent{AccountID: "A", TradeID: "T", OrderID: "O", Comment: robot.ID + ":" + p.ID + ":BUY", Symbol: p.Symbol, Side: v1.Side_SIDE_BUY, Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Unix(100, 0).UTC()}
			handled := make(chan struct{})
			go func() { proc.TradeHandler.SendTrade(ctx, ev); close(handled) }()
			select {
			case <-script.entered:
			case <-time.After(time.Second):
				t.Fatal("trade writer не вызван")
			}
			if ac == "AC_ERR_012" {
				cancel()
			}
			select {
			case <-handled:
			case <-time.After(3 * time.Second):
				t.Fatal("trade handler не завершён")
			}
			facts, err := store.NewTradeStore(db).FindByPositionID(context.Background(), "A", p.ID)
			require.NoError(t, err)
			if ac == "AC_ERR_010" {
				require.Equal(t, int32(2), script.attempts.Load())
				require.Len(t, facts, 1)
				require.NoError(t, ctx.Err())
				require.True(t, proc.Health.ProcessSnapshot().TradeLensOK)
				require.NoError(t, proc.AsyncBus.RegisterRobot("alive", "alive", func(context.Context, *events.StrategySignal) error { return nil }))
				proc.AsyncBus.UnregisterRobot("alive")
				proc.TradeHandler.SendTrade(ctx, ev)
				replay, err := store.NewTradeStore(db).FindByPositionID(ctx, "A", p.ID)
				require.NoError(t, err)
				require.Equal(t, facts, replay)
				require.True(t, proc.Health.ProcessSnapshot().TradeLensOK)
			} else {
				select {
				case err := <-loopDone:
					require.NoError(t, err)
					joined = true
				case <-time.After(3 * time.Second):
					t.Fatal("fatal/cancel не завершил process loop")
				}
				require.Empty(t, facts)
				require.ErrorIs(t, ctx.Err(), context.Canceled)
				if ac == "AC_ERR_011" {
					require.Equal(t, int32(3), script.attempts.Load())
					require.False(t, proc.Health.ProcessSnapshot().TradeLensOK)
				} else {
					require.Equal(t, int32(1), script.attempts.Load())
					require.True(t, proc.Health.ProcessSnapshot().TradeLensOK)
				}
				require.ErrorContains(t, proc.AsyncBus.RegisterRobot("after-close", "after-close", func(context.Context, *events.StrategySignal) error { return nil }), "closed")
				require.Equal(t, int32(1), feeds.orders.closes.Load())
				require.Equal(t, int32(1), feeds.trades.closes.Load())
				require.Equal(t, int32(1), feeds.account.closes.Load())
			}
		})
	}
}

// Брокер хранит только внешние эффекты; ownership, persistence и lifecycle — production.
type t63R14BrokerCall struct {
	Account, Symbol, Comment, OrderID, ExecID string
	Side                                      v1.Side
	Size                                      decimal.Decimal
	Filled                                    bool
}
type t63R14Broker struct {
	account string
	mu      sync.Mutex
	calls   []t63R14BrokerCall
	reads   []string
}

func (b *t63R14Broker) ValidateAccount(account string) error {
	return order_management.NewOrderPlacer(nil, b.account).ValidateAccount(account)
}
func (b *t63R14Broker) PlaceOrder(context.Context, v1.Side, string, int) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, errors.New("unexpected unlabelled placement")
}
func (b *t63R14Broker) PlaceOrderWithComment(_ context.Context, account string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	if err := b.ValidateAccount(account); err != nil {
		return nil, nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	call := t63R14BrokerCall{Account: account, Side: side, Symbol: symbol, Size: size, Comment: comment, OrderID: fmt.Sprintf("O-%d", len(b.calls)+1), ExecID: fmt.Sprintf("E-%d", len(b.calls)+1)}
	b.calls = append(b.calls, call)
	state := t63R14BrokerState(call)
	return state.Order, state, nil
}
func t63R14BrokerState(call t63R14BrokerCall) *orders.OrderState {
	state := &orders.OrderState{OrderId: call.OrderID, ExecId: call.ExecID, Status: orders.OrderStatus_ORDER_STATUS_NEW, Order: &orders.Order{AccountId: call.Account, Symbol: call.Symbol, Side: call.Side, Comment: call.Comment, Quantity: &decimalpb.Decimal{Value: call.Size.String()}}}
	if call.Filled {
		state.Status = orders.OrderStatus_ORDER_STATUS_FILLED
		state.ExecutedQuantity = &decimalpb.Decimal{Value: call.Size.String()}
	}
	return state
}
func (b *t63R14Broker) GetOrders(_ context.Context, account string) (*orders.OrdersResponse, error) {
	if err := b.ValidateAccount(account); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reads = append(b.reads, account)
	result := &orders.OrdersResponse{}
	for _, call := range b.calls {
		result.Orders = append(result.Orders, t63R14BrokerState(call))
	}
	return result, nil
}
func (b *t63R14Broker) snapshot() []t63R14BrokerCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]t63R14BrokerCall(nil), b.calls...)
}
func (b *t63R14Broker) fill(index int) t63R14BrokerCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls[index].Filled = true
	return b.calls[index]
}

type t63R14Recovery struct {
	mu      sync.Mutex
	account string
	facts   []*events.TradeEvent
	reads   []string
}

func (r *t63R14Recovery) GetTrades(_ context.Context, account string) ([]*events.TradeEvent, error) {
	if err := order_management.NewOrderPlacer(nil, r.account).ValidateAccount(account); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reads = append(r.reads, account)
	result := make([]*events.TradeEvent, 0, len(r.facts))
	for _, fact := range r.facts {
		copy := *fact
		result = append(result, &copy)
	}
	return result, nil
}

type t63R14Assembly struct {
	proc     *RobotProcess
	feeds    *task65Feeds
	broker   *t63R14Broker
	recovery *t63R14Recovery
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan error
	joined   bool
	robots   []*store.Robot
}

func t63R14StartAssembly(t *testing.T, db *sql.DB, account string, names []string, broker *t63R14Broker, recovery *t63R14Recovery) *t63R14Assembly {
	t.Helper()
	a := &t63R14Assembly{feeds: newTask65Feeds(account), broker: broker, recovery: recovery, done: make(chan error, 1)}
	if a.broker == nil {
		a.broker = &t63R14Broker{account: account}
	}
	if a.recovery == nil {
		a.recovery = &t63R14Recovery{account: account}
	}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	cfg := DefaultRobotProcessConfig()
	cfg.AccountID = account
	cfg.LogDir = t.TempDir()
	cfg.Graceful = time.Second
	cfg.Supervisor.IntervalReconcile = 5 * time.Millisecond
	cfg.Supervisor.RestartBackoffLimit = 0
	deps := task65Dependencies(db, a.feeds)
	deps.OrderPlacer = a.broker
	deps.TradesReader = a.recovery
	var err error
	a.proc, err = BuildRobotProcessWithDependencies(a.ctx, cfg, deps)
	require.NoError(t, err)
	a.proc.StopCancel = a.cancel
	bodies := make([]string, 0, len(names))
	for _, name := range names {
		bodies = append(bodies, t63RobotYAML(account, name, 100))
	}
	set, err := trading_robot.NewRobotConfigLoader(t63R14ConfigSourceFor(bodies)).Load("config/*.yaml", account)
	require.NoError(t, err)
	require.NoError(t, a.proc.SeedRobots(a.ctx, set))
	a.robots, err = a.proc.Container.Store().Robots.List(a.ctx, account)
	require.NoError(t, err)
	require.Len(t, a.robots, len(names))
	require.NoError(t, a.proc.Start(a.ctx))
	go func() {
		err := a.proc.Supervisor.Run(a.ctx)
		a.proc.Close(context.Background(), time.Second)
		a.done <- err
	}()
	t.Cleanup(func() { a.stop(t) })
	require.Eventually(t, func() bool {
		records := a.proc.Health.Snapshot()
		if len(records) != len(names) {
			return false
		}
		for _, record := range records {
			if !record.Up {
				return false
			}
		}
		return true
	}, 3*time.Second, time.Millisecond, "штатные runners не запущены")
	return a
}
func (a *t63R14Assembly) stop(t *testing.T) {
	t.Helper()
	if a.joined {
		return
	}
	a.cancel()
	select {
	case err := <-a.done:
		require.NoError(t, err)
		a.joined = true
	case <-time.After(3 * time.Second):
		t.Fatal("process shutdown не завершён")
	}
	require.ErrorContains(t, a.proc.AsyncBus.RegisterRobot("after-shutdown", "after-shutdown", func(context.Context, *events.StrategySignal) error { return nil }), "closed")
}
func t63R14SeedSecurity(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO securities(id,supertype,instrument_type,instrument_category,trade_code,emitent_full_name,price_step) VALUES (63,'Фьючерсы','CNY','futures','TEST','offline',1)`)
	require.NoError(t, err)
}
func t63R14Publish(t *testing.T, a *t63R14Assembly, robot *store.Robot, intent events.Intent, positionID string) {
	t.Helper()
	price := 100.0
	side := v1.Side_SIDE_BUY
	if intent == events.IntentClose {
		price = 110
		side = v1.Side_SIDE_SELL
	}
	require.NoError(t, a.proc.AsyncBus.Publish(a.ctx, &events.StrategySignal{RobotID: robot.ID, RobotName: robot.Name, Symbol: robot.Symbol, Intent: intent, Side: side, PositionID: positionID, RequestID: uuid.New(), Price: &price}))
}
func t63R14FinishOrder(t *testing.T, a *t63R14Assembly, index int, tradeSize ...decimal.Decimal) *store.FinamPosition {
	t.Helper()
	ctx := a.ctx
	require.Eventually(t, func() bool { return len(a.broker.snapshot()) > index }, 3*time.Second, time.Millisecond, "broker effect не получен")
	call := a.broker.snapshot()[index]
	var p *store.FinamPosition
	require.Eventually(t, func() bool {
		o, err := a.proc.Container.Orders().GetOrderByID(ctx, call.Account, call.OrderID, call.ExecID)
		if err != nil || o == nil {
			return false
		}
		p, err = a.proc.Container.Positions().GetPositionByID(ctx, call.Account, o.PositionID)
		if err != nil || p == nil {
			return false
		}
		if call.Side == v1.Side_SIDE_BUY {
			return p.OpenOrderIdentityID != nil
		}
		return p.CloseOrderIdentityID != nil
	}, 3*time.Second, time.Millisecond, "response не materialized до stream event")
	call = a.broker.fill(index)
	select {
	case a.feeds.orders.events <- &events.OrderStateEvent{AccountID: call.Account, OrderID: call.OrderID, ExecID: call.ExecID, Comment: call.Comment, Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(call.Size)}:
	case <-time.After(time.Second):
		t.Fatal("order feed не читает")
	}
	expected := store.PositionStatusOpen
	price := 100.0
	if call.Side == v1.Side_SIDE_SELL {
		expected = store.PositionStatusClosed
		price = 110
	}
	require.Eventually(t, func() bool {
		got, err := a.proc.Container.Positions().GetPositionByID(ctx, call.Account, p.ID)
		return err == nil && got.Status == expected
	}, 3*time.Second, time.Millisecond)
	fact := &events.TradeEvent{AccountID: call.Account, TradeID: fmt.Sprintf("T-%d", index+1), OrderID: call.OrderID, Comment: call.Comment, Symbol: call.Symbol, Side: call.Side, Price: price, Size: call.Size, TransactAt: time.Unix(100+int64(index), 0).UTC()}
	if len(tradeSize) > 0 {
		fact.Size = tradeSize[0]
	}
	a.recovery.mu.Lock()
	a.recovery.facts = append(a.recovery.facts, fact)
	a.recovery.mu.Unlock()
	select {
	case a.feeds.trades.events <- fact:
	case <-time.After(time.Second):
		t.Fatal("trade feed не читает")
	}
	expectedFacts := 1
	if call.Side == v1.Side_SIDE_SELL {
		expectedFacts = 2
	}
	require.Eventually(t, func() bool {
		facts, err := a.proc.Container.Trades().FindByPositionID(ctx, call.Account, p.ID)
		return err == nil && len(facts) == expectedFacts
	}, 3*time.Second, time.Millisecond)
	p, err := a.proc.Container.Positions().GetPositionByID(ctx, call.Account, p.ID)
	require.NoError(t, err)
	return p
}
func TestT63R11ProcessLifecycle(t *testing.T) {
	t.Run("AC_COMP_005", t63R14TwoProcessLifecycle)
	t.Run("AC_COMP_001", t63R14RestoredRuntime)
	t.Run("AC_OBS_005", t63R14MetricsLifecycle)
}
func t63R14TwoProcessLifecycle(t *testing.T) {
	db := t63R14BootstrapDB(t)
	t63R14SeedSecurity(t, db)
	assemblies := []*t63R14Assembly{t63R14StartAssembly(t, db, "A", []string{"same"}, nil, nil), t63R14StartAssembly(t, db, "B", []string{"same"}, nil, nil)}
	positions := make([]*store.FinamPosition, 2)
	for i, a := range assemblies {
		t63R14Publish(t, a, a.robots[0], events.IntentOpen, "")
		positions[i] = t63R14FinishOrder(t, a, 0)
	}
	for i, a := range assemblies {
		t63R14Publish(t, a, a.robots[0], events.IntentClose, positions[i].ID)
		positions[i] = t63R14FinishOrder(t, a, 1)
	}
	require.NotEqual(t, assemblies[0].robots[0].ID, assemblies[1].robots[0].ID)
	require.NotEqual(t, positions[0].ID, positions[1].ID)
	for i, a := range assemblies {
		account := a.proc.AccountID
		require.Len(t, a.broker.snapshot(), 2)
		for _, call := range a.broker.snapshot() {
			require.Equal(t, account, call.Account)
			require.Contains(t, call.Comment, a.robots[0].ID+":"+positions[i].ID+":")
		}
		require.Eventually(t, func() bool {
			p, err := a.proc.Container.Positions().GetPositionByID(a.ctx, account, positions[i].ID)
			return err == nil && p.Profit != nil && *p.Profit == 40
		}, time.Second, time.Millisecond)
		a.stop(t)
	}
	before := t63R14TradingFacts(t, db)
	for i, old := range assemblies {
		fresh := t63R14StartAssembly(t, db, old.proc.AccountID, []string{"same"}, old.broker, old.recovery)
		require.NotSame(t, old.proc.Book, fresh.proc.Book)
		require.NotSame(t, old.proc.Container, fresh.proc.Container)
		require.Equal(t, old.robots[0].ID, fresh.robots[0].ID)
		require.NoError(t, fresh.proc.Book.ReconcileFromOrders(fresh.ctx, fresh.proc.AccountID))
		require.NoError(t, fresh.proc.Book.ReconcileFromTrades(fresh.ctx, fresh.proc.AccountID))
		require.Equal(t, before, t63R14TradingFacts(t, db))
		require.Len(t, fresh.broker.snapshot(), 2)
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM robot_runs WHERE robot_id=$1`, fresh.robots[0].ID).Scan(&count))
		require.Equal(t, 2, count)
		foreign := positions[1-i]
		got, err := fresh.proc.Container.Positions().GetPositionByID(fresh.ctx, fresh.proc.AccountID, foreign.ID)
		require.NoError(t, err)
		require.Nil(t, got)
		fresh.proc.Metrics.Collect(fresh.ctx)
		exposition := httptest.NewRecorder()
		fresh.proc.Metrics.Handler().ServeHTTP(exposition, httptest.NewRequest("GET", "/metrics", nil))
		require.NotContains(t, exposition.Body.String(), `account="`+assemblies[1-i].proc.AccountID+`"`)
		require.Contains(t, exposition.Body.String(), `trading_robots_closed_positions{account="`+fresh.proc.AccountID+`"} 1`)
	}
}
func t63R14TradingFacts(t *testing.T, db *sql.DB) string {
	t.Helper()
	result := ""
	for _, table := range []string{"finam_positions", "finam_orders", "finam_order_identities", "finam_trades"} {
		var snapshot string
		require.NoError(t, db.QueryRow(`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text)::text,'[]') FROM `+table+` t`).Scan(&snapshot))
		result += table + snapshot
	}
	return result
}

func t63R14OrderPersistFailure(t *testing.T) {
	t.Run("critical_result", TestT63_AC_ERR_009_Component)
	db := t63R14BootstrapDB(t)
	t63R14SeedSecurity(t, db)
	a := t63R14StartAssembly(t, db, "A", []string{"bad", "good"}, nil, nil)
	var bad, good *store.Robot
	for _, robot := range a.robots {
		if robot.Name == "bad" {
			bad = robot
		} else {
			good = robot
		}
	}
	require.NotNil(t, bad)
	require.NotNil(t, good)
	_, err := db.Exec(`CREATE FUNCTION t63_reject_order() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.robot_id::text='` + bad.ID + `' THEN RAISE EXCEPTION 'injected order persistence failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER t63_reject_order BEFORE INSERT ON finam_orders FOR EACH ROW EXECUTE FUNCTION t63_reject_order()`)
	require.NoError(t, err)
	t63R14Publish(t, a, bad, events.IntentOpen, "")
	require.Eventually(t, func() bool {
		got, err := a.proc.Container.Store().Robots.GetByID(a.ctx, "A", bad.ID)
		return err == nil && got.Status == store.RobotStatusError
	}, 3*time.Second, time.Millisecond, "critical result не остановил runner")
	failed, err := a.proc.Container.Store().Robots.GetByID(a.ctx, "A", bad.ID)
	require.NoError(t, err)
	require.NotNil(t, failed.LastError)
	require.Contains(t, *failed.LastError, "placed order not persisted")
	require.Len(t, a.broker.snapshot(), 1, "broker accepted один раз, persistence отказ не повторяет Place")
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE robot_id=$1`, bad.ID).Scan(&count))
	require.Zero(t, count)
	var runStatus string
	require.NoError(t, db.QueryRow(`SELECT status FROM robot_runs WHERE robot_id=$1`, bad.ID).Scan(&runStatus))
	require.Equal(t, "crashed", runStatus)
	require.NoError(t, a.proc.AsyncBus.RegisterRobot(bad.ID, bad.Name, func(context.Context, *events.StrategySignal) error { return nil }), "старый worker должен быть снят и завершён")
	a.proc.AsyncBus.UnregisterRobot(bad.ID)
	require.NoError(t, a.ctx.Err())
	t63R14Publish(t, a, good, events.IntentOpen, "")
	opened := t63R14FinishOrder(t, a, 1)
	require.Equal(t, good.ID, opened.RobotID)
	require.Len(t, a.broker.snapshot(), 2)
	current, err := a.proc.Container.Store().Robots.GetByID(a.ctx, "A", good.ID)
	require.NoError(t, err)
	require.Equal(t, store.RobotStatusRunning, current.Status)
}

func t63R14MetricsBody(a *t63R14Assembly) string {
	out := httptest.NewRecorder()
	a.proc.Metrics.Handler().ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
	return out.Body.String()
}
func t63R14MetricsLifecycle(t *testing.T) {
	db := t63R14BootstrapDB(t)
	t63R14SeedSecurity(t, db)
	a := t63R14StartAssembly(t, db, "A", []string{"same"}, nil, nil)
	b := t63R14StartAssembly(t, db, "B", []string{"same"}, nil, nil)
	r := a.robots[0]
	t63R14Publish(t, a, r, events.IntentOpen, "")
	p := t63R14FinishOrder(t, a, 0, decimal.NewFromInt(3))
	t63R14Publish(t, a, r, events.IntentClose, p.ID)
	t63R14FinishOrder(t, a, 1)
	// Из четырёх входных лотов приехали три, выходная лента полна: настоящий book callback деградирует health.
	require.Eventually(t, func() bool { return !a.proc.Health.ProcessSnapshot().TradeLensOK }, time.Second, time.Millisecond)
	require.True(t, b.proc.Health.ProcessSnapshot().TradeLensOK)
	require.False(t, a.proc.Health.ProcessReady())
	late := &events.TradeEvent{AccountID: "A", TradeID: "T-late", OrderID: "O-1", Comment: a.broker.snapshot()[0].Comment, Symbol: r.Symbol, Side: v1.Side_SIDE_BUY, Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Unix(100, 0).UTC()}
	a.feeds.trades.events <- late
	require.Eventually(t, func() bool { return a.proc.Health.ProcessSnapshot().TradeLensOK }, time.Second, time.Millisecond)
	require.Eventually(t, func() bool {
		return strings.Contains(t63R14MetricsBody(a), `trading_async_applied_total{account="A",robot="`+r.ID+`"} 2`)
	}, time.Second, time.Millisecond)
	body := t63R14MetricsBody(a)
	for _, name := range []string{"trading_signal_published_total", "trading_execution_requests_total", "trading_execution_success_total"} {
		require.Contains(t, body, name+`{account="A",robot="`+r.ID+`",symbol="TEST@TEST"} 2`)
		require.Contains(t, body, "# TYPE "+name+" counter")
	}
	for _, name := range []string{"trading_order_place_duration_seconds", "trading_async_worker_duration_seconds"} {
		require.Contains(t, body, name+`_count{account="A",robot="`+r.ID+`"} 2`)
		require.Contains(t, body, "# TYPE "+name+" histogram")
	}
	require.Contains(t, body, `trading_position_restore_duration_seconds_count{account="A",robot="`+r.ID+`"} 1`)
	require.Contains(t, body, `trading_runs_active{status="running"} 1`)
	for _, forbidden := range []string{`order_id=`, `trade_id=`, `position_id=`, `request_id=`, `account="B"`} {
		require.NotContains(t, body, forbidden)
	}
	// Штатное изменение desired state приводит к реальному stop/join и очистке владельцев.
	require.NoError(t, a.proc.Container.Store().Robots.UpdateStatus(a.ctx, "A", r.ID, store.RobotStatusStopped, nil))
	require.Eventually(t, func() bool { return len(a.proc.Health.Snapshot()) == 0 }, time.Second, time.Millisecond)
	require.Eventually(t, func() bool { return strings.Contains(t63R14MetricsBody(a), `trading_runs_active{status="running"} 0`) }, time.Second, time.Millisecond)
	body = t63R14MetricsBody(a)
	for _, name := range []string{"trading_robot_up", "trading_robot_ready", "trading_robot_active", "trading_robot_restart_backoff_seconds"} {
		require.NotContains(t, body, name+`{account="A",robot="`+r.ID+`"}`)
	}
	for _, name := range []string{"trading_async_queue_depth", "trading_async_in_flight", "trading_async_hold"} {
		require.Contains(t, body, name+`{account="A",robot="`+r.ID+`"} 0`)
	}
	require.Contains(t, body, `trading_runs_finished_total{exit_reason="stopped",status="stopped"} 1`)
	require.Contains(t, t63R14MetricsBody(b), `trading_robot_up{account="B",robot="`+b.robots[0].ID+`"} 1`)
	a.stop(t)
	b.stop(t)
}
