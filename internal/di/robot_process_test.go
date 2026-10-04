package di

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/supervisor"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type t63OrderPlacer struct {
	accountID string
	response  *orders.OrdersResponse
	calls     int
}

func (f *t63OrderPlacer) PlaceOrder(context.Context, v1.Side, string, int) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, nil
}
func (f *t63OrderPlacer) PlaceOrderWithComment(context.Context, string, v1.Side, string, decimal.Decimal, string) (*orders.Order, *orders.OrderState, error) {
	return nil, nil, nil
}
func (f *t63OrderPlacer) GetOrders(context.Context, string) (*orders.OrdersResponse, error) {
	f.calls++
	return f.response, nil
}

type t63AccountService struct {
	response *accounts.TradesResponse
	calls    int
}

func t63RobotYAML(accountID, name string, capital int) string {
	return fmt.Sprintf(`account_id: %q
name: %q
strategy_type: "FuturesUniversalClassic"
symbol: "TEST@TEST"
exchange: "finam"
config:
  version: 1
  instrument_type: "CNY"
  start_capital: %d
`, accountID, name, capital)
}

func t63LoadSet(t *testing.T, accountID string, files map[string]string) trading_robot.RobotConfigSet {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	set, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), accountID)
	require.NoError(t, err)
	return set
}

func (f *t63AccountService) GetAccount(context.Context, string) (*accounts.GetAccountResponse, error) {
	return nil, nil
}
func (f *t63AccountService) GetTrades(context.Context, string, time.Time, time.Time, int32) (*accounts.TradesResponse, error) {
	f.calls++
	return f.response, nil
}
func (f *t63AccountService) GetTransactions(context.Context, string, time.Time, time.Time, int32) (*accounts.TransactionsResponse, error) {
	return nil, nil
}

// TestNewAccountScopedMetrics_Wiring проверяет, что DI создаёт оба новых helper в общем registry
// и зашивает в их series один process account (AC-HAPPY.1/10/12/15).
func TestNewAccountScopedMetrics_Wiring(t *testing.T) {
	m := monitoring.NewMetrics(nil, nil, "account-1")
	positions, account := newAccountScopedMetrics(m, "account-1")

	positions.SetPositionSize("robot-1", "SBER", 2)
	account.SetEquity(1000)
	account.SetPositionNotional("SBER", 250)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	require.Contains(t, body, `trading_position_size{account="account-1",robot="robot-1",symbol="SBER"} 2`)
	require.Contains(t, body, `trading_account_equity{account="account-1"} 1000`)
	require.Contains(t, body, `trading_position_notional{account="account-1",symbol="SBER"} 250`)
}

// TestDefaultRobotProcessConfig — дефолты процесса (фаза 5): единый журнал (LOG_DIR, не имя робота),
// таймфрейм M1, дефолтный supervisor-конфиг, seed-glob, graceful-бюджет из config.GracefulShutdownTimeout.
func TestDefaultRobotProcessConfig(t *testing.T) {
	t.Setenv("LOG_DIR", "")
	cfg := DefaultRobotProcessConfig()

	require.Equal(t, "logs", cfg.LogDir, "LOG_DIR по умолчанию")
	require.Equal(t, "process.log", cfg.LogFile, "единый журнал — не из имени робота (R6.29)")
	require.Equal(t, marketdata.TimeFrame_TIME_FRAME_M1, cfg.Timeframe)
	require.Equal(t, "config/robot/*.yaml", cfg.Glob)
	require.Equal(t, config.GracefulShutdownTimeout, cfg.Graceful)
	require.NotNil(t, cfg.Supervisor)
	require.NoError(t, cfg.Supervisor.Validate())
	require.NotNil(t, cfg.Health)
	require.NoError(t, cfg.Health.Validate())
}

func TestT63ProcessBuilderUsesExplicitAccountAndRejectsIncompleteBundle(t *testing.T) {
	t.Setenv("FINAM_ACCOUNT_ID", "")
	cfg := DefaultRobotProcessConfig()
	cfg.AccountID = "account-from-caller"
	cfg.LogDir = t.TempDir()
	_, err := BuildRobotProcessWithDependencies(context.Background(), cfg, RobotProcessDependencies{})
	require.ErrorContains(t, err, "robot process store is required")
	require.NotContains(t, err.Error(), "FINAM_ACCOUNT_ID")
}

// TestApplyProcessConfig_HealthBlock — блок `health:` из файла применяется к дефолтам (t-26, AC-HAPPY.9).
func TestApplyProcessConfig_HealthBlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	content := `supervisor:
  interval_reconcile: "750ms"
health:
  price_staleness_threshold: "3m"
  ready_fatal_window: 30
  schedule_cache_ttl: "1m"
  bootstrap_window: 45
  health_interval: "1s"
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	cfg := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg, path))

	require.Equal(t, 3*time.Minute, cfg.Health.PriceStalenessThreshold)
	require.Equal(t, 30*time.Second, cfg.Health.ReadyFatalWindow)
	require.Equal(t, time.Minute, cfg.Health.ScheduleCacheTTL)
	require.Equal(t, 45*time.Second, cfg.Health.BootstrapWindow)
	require.Equal(t, time.Second, cfg.Health.HealthInterval)
}

// TestApplyProcessConfig_HealthInvalid — невалидный health (<=0) → ошибка старта (AC-EDGE.5), а не дефолт.
// (0 трактуется rawDuration как «поле не задано» — дефолт, по соглашению supervisor-конфига; ветка
// ошибки срабатывает на явно невалидном отрицательном значении, которое пропагируется в конфиг.)
func TestApplyProcessConfig_HealthInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	require.NoError(t, os.WriteFile(path, []byte("health:\n  price_staleness_threshold: -1\n"), 0o644))

	cfg := DefaultRobotProcessConfig()
	require.Error(t, ApplyProcessConfig(cfg, path))
}

// TestApplyProcessConfig_HealthMissing — отсутствие блока `health:` — не ошибка, дефолты (AC-HAPPY.9).
func TestApplyProcessConfig_HealthMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	require.NoError(t, os.WriteFile(path, []byte("supervisor:\n  interval_reconcile: \"750ms\"\n"), 0o644))

	cfg := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg, path))
	require.Equal(t, config.DefaultHealthConfig(), cfg.Health)
}

// TestApplyProcessConfig_SupervisorBlock — блок `supervisor:` из файла применяется к дефолтам (R7.31/32).
func TestApplyProcessConfig_SupervisorBlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	content := `supervisor:
  interval_reconcile: "750ms"
  restart_backoff_step: 1.5
  restart_backoff_max: "90s"
  restart_backoff_limit: 7
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	cfg := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg, path))

	require.Equal(t, 750*time.Millisecond, cfg.Supervisor.IntervalReconcile)
	require.Equal(t, 1500*time.Millisecond, cfg.Supervisor.RestartBackoffStep) // число = секунды
	require.Equal(t, 90*time.Second, cfg.Supervisor.RestartBackoffMax)
	require.Equal(t, 7, cfg.Supervisor.RestartBackoffLimit)
}

// TestApplyProcessConfig_Invalid — невалидный supervisor (max < step) → ошибка старта (AC-HAPPY.18),
// а не тихий дефолт.
func TestApplyProcessConfig_Invalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	require.NoError(t, os.WriteFile(path, []byte("supervisor:\n  restart_backoff_max: \"1s\"\n  restart_backoff_step: \"5s\"\n"), 0o644))

	cfg := DefaultRobotProcessConfig()
	require.Error(t, ApplyProcessConfig(cfg, path))
}

// TestApplyProcessConfig_MissingFile — отсутствующий файл конфига — не ошибка (только дефолты).
func TestApplyProcessConfig_MissingFile(t *testing.T) {
	cfg := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg, filepath.Join(t.TempDir(), "nope.yaml")))
	require.Equal(t, config.DefaultSupervisorConfig().IntervalReconcile, cfg.Supervisor.IntervalReconcile)
}

// TestApplyProcessConfig_LeaseTTL_YAMLAndEnv — lease_ttl из YAML-блока и env ROBOT_LEASE_TTL (T-28 req 10).
func TestApplyProcessConfig_LeaseTTL_YAMLAndEnv(t *testing.T) {
	// YAML: lease_ttl строкой duration.
	dir := t.TempDir()
	path := filepath.Join(dir, "process.yaml")
	require.NoError(t, os.WriteFile(path, []byte("supervisor:\n  lease_ttl: \"90s\"\n"), 0o644))
	cfg := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg, path))
	require.Equal(t, 90*time.Second, cfg.Supervisor.LeaseTTL)

	// env ROBOT_LEASE_TTL перекрывает YAML (как ROBOT_CONF_INTERVAL).
	t.Setenv("ROBOT_LEASE_TTL", "3m")
	cfg2 := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg2, path))
	require.Equal(t, 3*time.Minute, cfg2.Supervisor.LeaseTTL)

	// Невалидный env → ошибка.
	t.Setenv("ROBOT_LEASE_TTL", "garbage")
	cfg3 := DefaultRobotProcessConfig()
	require.Error(t, ApplyProcessConfig(cfg3, path))

	// Невалидный lease_ttl в YAML (нарушает 3*interval) → ошибка старта (AC-ERR.5).
	t.Setenv("ROBOT_LEASE_TTL", "")
	bad := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(bad, []byte("supervisor:\n  lease_ttl: \"3s\"\n"), 0o644))
	cfg4 := DefaultRobotProcessConfig()
	require.Error(t, ApplyProcessConfig(cfg4, bad))

	// Граница ровно 3*interval проходит.
	edge := filepath.Join(dir, "edge.yaml")
	require.NoError(t, os.WriteFile(edge, []byte("supervisor:\n  lease_ttl: \"6s\"\n  interval_reconcile: \"2s\"\n"), 0o644))
	cfg5 := DefaultRobotProcessConfig()
	require.NoError(t, ApplyProcessConfig(cfg5, edge))
}

// TestNewInstanceID_Format — формат <uuid>@<host>:<pid> (T-28 req 10).
func TestNewInstanceID_Format(t *testing.T) {
	id := newInstanceID()
	require.Contains(t, id, "@")
	require.Contains(t, id, ":")
	parts := splitN(id, "@", 2)
	require.Len(t, parts, 2)
	uuidPart, rest := parts[0], parts[1]
	// uuid-часть — валидный uuid (36 символов); host:pid непустые.
	require.Len(t, uuidPart, 36)
	require.NotEmpty(t, uuidPart)
	require.NotEmpty(t, rest)
	require.NotEmpty(t, splitN(rest, ":", 2)[0], "host непуст")
	require.NotEmpty(t, splitN(rest, ":", 2)[1], "pid непуст")
}

// splitN — обёртка strings.SplitN для теста (избегаем лишнего импорта в одном месте).
func splitN(s, sep string, n int) []string {
	out := []string{}
	start := 0
	for i := 0; i < len(s) && len(out) < n-1; i++ {
		if string(s[i]) == sep {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// TestNewInstanceID_Uniqueness — уникальность между двумя вызовами (uuid-часть).
func TestNewInstanceID_Uniqueness(t *testing.T) {
	require.NotEqual(t, newInstanceID(), newInstanceID())
}

func TestT63_AC_HAPPY_002_Component(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"a.yaml": t63RobotYAML("A", "alpha", 100), "a-copy.yaml": t63RobotYAML("A", "alpha", 100),
		"b.yaml": t63RobotYAML("A", "beta", 200), "foreign.yaml": t63RobotYAML("B", "foreign", 300),
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	set, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(t63RobotYAML("A", "changed", 999)), 0o600))
	var names []string
	err = applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(_ context.Context, rc *trading_robot.RobotConfig) (*store.Robot, error) {
		names = append(names, rc.Name)
		return &store.Robot{ID: rc.Name, AccountID: rc.AccountID, Name: rc.Name, Status: store.RobotStatusRunning}, nil
	})
	require.NoError(t, err)
	require.Equal(t, []string{"alpha", "beta"}, names)
}

func TestT63_AC_STATE_001_Component(t *testing.T) {
	set := t63LoadSet(t, "A", map[string]string{"robot.yaml": t63RobotYAML("A", "stopped", 100)})
	err := applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		return &store.Robot{ID: "same-id", AccountID: "A", Name: "stopped", Status: store.RobotStatusStopped}, nil
	})
	require.NoError(t, err)
}

func TestT63_AC_STATE_002_Component(t *testing.T) {
	set := t63LoadSet(t, "A", map[string]string{"robot.yaml": t63RobotYAML("A", "terminated", 100)})
	var gotID string
	err := applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		gotID = "existing-id"
		return &store.Robot{ID: gotID, AccountID: "A", Status: store.RobotStatusRunning}, nil
	})
	require.NoError(t, err)
	require.Equal(t, "existing-id", gotID)
}

func TestT63_AC_EDGE_001_Component(t *testing.T) {
	set := t63LoadSet(t, "A", nil)
	calls := 0
	require.NoError(t, applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		calls++
		return nil, nil
	}))
	require.Zero(t, calls)
}

func TestT63_AC_EDGE_002_Component(t *testing.T) {
	set := t63LoadSet(t, "A", map[string]string{"foreign.yaml": t63RobotYAML("B", "foreign", 100)})
	calls := 0
	require.NoError(t, applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		calls++
		return nil, nil
	}))
	require.Zero(t, calls)
}

func TestT63_AC_ERR_001_Component(t *testing.T) {
	_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(t.TempDir(), "missing", "*.yaml"), "A")
	require.Error(t, err)
}

func TestT63_AC_ERR_002_Component(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "good.yaml"), []byte(t63RobotYAML("A", "good", 100)), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("account_id: A\nname: bad\n"), 0o600))
	_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.Error(t, err)
}

func TestT63_AC_ERR_003_Component(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(t63RobotYAML("A", "same", 100)), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.yaml"), []byte(t63RobotYAML("A", "same", 200)), 0o600))
	_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.Error(t, err)
}

func TestT63_AC_ERR_004_Component(t *testing.T) {
	set := t63LoadSet(t, "A", map[string]string{"a.yaml": t63RobotYAML("A", "alpha", 100), "b.yaml": t63RobotYAML("A", "beta", 200)})
	calls := 0
	err := applyRobotConfigs(context.Background(), zap.NewNop(), "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		calls++
		return nil, fmt.Errorf("store unavailable")
	})
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestT63_AC_ERR_013_Component(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "robot.yaml")
	require.NoError(t, os.WriteFile(path, []byte(t63RobotYAML("A", "valid", 100)), 0o600))
	_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte("account_id: A\nname: invalid\n"), 0o600))
	_, err = trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.Error(t, err)
}

func TestT63_AC_CONF_001_Contract(t *testing.T) {
	dir := t.TempDir()
	body := strings.Replace(t63RobotYAML("A", "robot", 100), "account_id: \"A\"\n", "", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "robot.yaml"), []byte(body), 0o600))
	_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
	require.Error(t, err)
}

func TestT63_AC_CONF_002_Contract(t *testing.T) {
	for _, accountID := range []string{"AbC", "abc", "00123", "123"} {
		set := t63LoadSet(t, accountID, map[string]string{"robot.yaml": t63RobotYAML(accountID, "robot", 100)})
		require.Equal(t, accountID, set.Configs()[0].AccountID)
	}
}

func TestT63_AC_CONF_003_Contract(t *testing.T) {
	for _, accountID := range []string{" A", "A ", "\tA"} {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "robot.yaml"), []byte(t63RobotYAML(accountID, "robot", 100)), 0o600))
		_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), accountID)
		require.Error(t, err)
	}
}

func TestT63_AC_CONF_004_Contract(t *testing.T) {
	name := strings.Repeat("я", 255)
	set := t63LoadSet(t, "A", map[string]string{"robot.yaml": t63RobotYAML("A", name, 100)})
	require.Equal(t, name, set.Configs()[0].Name)
	require.Equal(t, 255, len([]rune(set.Configs()[0].Name)))
}

func TestT63_AC_CONF_005_Contract(t *testing.T) {
	for _, name := range []string{"", " name", "name ", strings.Repeat("я", 256)} {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "robot.yaml"), []byte(t63RobotYAML("A", name, 100)), 0o600))
		_, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.Error(t, err)
	}
}

func TestT63_AC_OBS_004_Contract(t *testing.T) {
	var logBuffer bytes.Buffer
	logger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&logBuffer), zapcore.DebugLevel))
	ctx := context.Background()

	empty := t63LoadSet(t, "account-a", nil)
	require.NoError(t, applyRobotConfigs(ctx, logger, "account-a", empty, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		t.Fatal("empty set must not call ensure")
		return nil, nil
	}))

	set := t63LoadSet(t, "account-a", map[string]string{"robot.yaml": t63RobotYAML("account-a", "local-name", 100)})
	require.NoError(t, applyRobotConfigs(ctx, logger, "account-a", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		return &store.Robot{ID: "11111111-1111-4111-8111-111111111111", AccountID: "account-a", Name: "local-name", Symbol: "T63@TEST", Status: store.RobotStatusStopped}, nil
	}))
	conflict := &types.IdentityError{Kind: types.ErrContentConflict, Reason: "trade payload differs"}
	err := applyRobotConfigs(ctx, logger, "account-a", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		return nil, conflict
	})
	require.ErrorIs(t, err, types.ErrContentConflict)

	var entries []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logBuffer.String()), "\n") {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	require.Len(t, entries, 3)
	require.Equal(t, "seed: robot config outcome", entries[0]["msg"])
	require.Equal(t, trading_robot.RobotConfigDiagnosticEmptySelected, entries[0]["reason"])
	require.Equal(t, "account-a", entries[0]["account"])
	require.NotEmpty(t, entries[0]["source"])
	require.Contains(t, entries[1]["msg"], "НЕ будет запущен")
	require.Equal(t, "account-a", entries[1]["account"])
	require.Equal(t, "local-name", entries[1]["robot_name"])
	require.Equal(t, "11111111-1111-4111-8111-111111111111", entries[1]["robot_id"])
	require.Equal(t, "seed: не удалось зарегистрировать робота", entries[2]["msg"])
	require.Equal(t, "account-a", entries[2]["account"])
	require.Equal(t, "local-name", entries[2]["name"])
	require.Contains(t, entries[2]["error"], "trade payload differs")

	_, mismatchErr := brokerOrderReader{accountID: "account-a", placer: &t63OrderPlacer{accountID: "account-a"}}.GetOrders(ctx, "account-b")
	require.Error(t, mismatchErr)
	require.Contains(t, mismatchErr.Error(), `request account "account-b"`)
	require.Contains(t, mismatchErr.Error(), `bound account "account-a"`)
}

func TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn(t *testing.T) {
	var logBuffer bytes.Buffer
	logger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&logBuffer), zapcore.DebugLevel))
	dir := t.TempDir()
	for name, body := range map[string]string{
		"a.yaml": t63RobotYAML("account-a", "same", 100),
		"b.yaml": t63RobotYAML("account-a", "same", 100),
		"c.yaml": t63RobotYAML("account-b", "foreign", 100),
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	set, err := trading_robot.NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "account-a")
	require.NoError(t, err)
	applyCalls := 0
	require.NoError(t, applyRobotConfigs(context.Background(), logger, "account-a", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		applyCalls++
		return &store.Robot{ID: "robot-id", AccountID: "account-a", Name: "same", Status: store.RobotStatusStopped}, nil
	}))
	require.Equal(t, 1, applyCalls, "identical configs collapse before the apply callback")

	var entries []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logBuffer.String()), "\n") {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		if entry["msg"] == "seed: robot config outcome" {
			entries = append(entries, entry)
		}
	}
	require.Len(t, entries, 2)
	require.Equal(t, trading_robot.RobotConfigDiagnosticIdenticalDuplicate, entries[0]["reason"])
	require.Equal(t, "same", entries[0]["name"])
	require.Equal(t, trading_robot.RobotConfigDiagnosticForeignAccount, entries[1]["reason"])
	require.Equal(t, "account-b", entries[1]["account"])
	require.Equal(t, "foreign", entries[1]["name"])
	require.NotContains(t, logBuffer.String(), "start_capital")
}

func TestT63_AC_SEC_007_Contract(t *testing.T) {
	const secretMarker = "T63_SYNTHETIC_AUTH_SECRET_DO_NOT_EMIT"
	type authContextKey struct{}
	ctx := context.WithValue(context.Background(), authContextKey{}, secretMarker)
	var logBuffer bytes.Buffer
	logger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&logBuffer), zapcore.DebugLevel))
	set := t63LoadSet(t, "safe-account", map[string]string{"robot.yaml": t63RobotYAML("safe-account", "safe-name", 100)})
	err := applyRobotConfigs(ctx, logger, "safe-account", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) {
		return nil, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "typed aliases conflict"}
	})
	require.ErrorIs(t, err, types.ErrIdentityConflict)

	m := monitoring.NewMetrics(nil, nil, "safe-account")
	recorder := m.NewTradingRecorder("safe-account")
	recorder.ExecutionFailed("safe-robot", "T63@TEST")
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()
	m.Handler().ServeHTTP(response, req)

	var diagnostics strings.Builder
	diagnostics.WriteString(err.Error())
	diagnostics.WriteString(response.Body.String())
	diagnostics.WriteString(logBuffer.String())
	out := diagnostics.String()
	require.NotContains(t, out, secretMarker)
	require.Contains(t, out, "safe-account")
	require.Contains(t, out, "safe-name")
	require.Contains(t, out, "safe-robot")
}

func TestT63_AC_REC_003_Component(t *testing.T) {
	ordersSource := &t63OrderPlacer{accountID: "account-a"}
	orderReader := brokerOrderReader{accountID: "account-a", placer: ordersSource}
	_, err := orderReader.GetOrders(context.Background(), "account-b")
	require.Error(t, err)
	require.Zero(t, ordersSource.calls, "чужой request отклоняется до transport")

	tradesSource := &t63AccountService{}
	tradeReader := brokerTradesReader{accountID: "account-a", svc: tradesSource}
	_, err = tradeReader.GetTrades(context.Background(), "account-b")
	require.Error(t, err)
	require.Zero(t, tradesSource.calls, "чужой recovery request отклоняется до transport")
}

func TestT63_AC_SEC_001_Contract(t *testing.T) {
	ordersSource := &t63OrderPlacer{accountID: "account-a", response: &orders.OrdersResponse{Orders: []*orders.OrderState{{
		OrderId: "foreign", Order: &orders.Order{AccountId: "account-b"},
	}}}}
	orderReader := brokerOrderReader{accountID: "account-a", placer: ordersSource}
	gotOrders, err := orderReader.GetOrders(context.Background(), "account-a")
	require.Error(t, err)
	require.Empty(t, gotOrders)

	tradesSource := &t63AccountService{response: &accounts.TradesResponse{Trades: []*v1.AccountTrade{{
		TradeId: "foreign", AccountId: "account-b",
	}}}}
	tradeReader := brokerTradesReader{accountID: "account-a", svc: tradesSource}
	gotTrades, err := tradeReader.GetTrades(context.Background(), "account-a")
	require.Error(t, err)
	require.Empty(t, gotTrades)
}

func TestT63_AC_SEC_002_Contract(t *testing.T) {
	ordersSource := &t63OrderPlacer{accountID: "account-a", response: &orders.OrdersResponse{Orders: []*orders.OrderState{{
		OrderId: "state-without-order",
	}}}}
	reader := brokerOrderReader{accountID: "account-a", placer: ordersSource}
	got, err := reader.GetOrders(context.Background(), "account-a")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "state-without-order", got[0].ID)
}

func (p *t63OrderPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

func TestT63R11StreamScope(t *testing.T) {
	t.Run("AC_SEC_001", func(t *testing.T) {
		for _, account := range []string{"", "B", "A"} {
			t.Run("payload_"+account, func(t *testing.T) {
				source := &t63OrderPlacer{accountID: "A", response: &orders.OrdersResponse{Orders: []*orders.OrderState{{OrderId: "O", Order: &orders.Order{AccountId: account}}}}}
				orderReader := brokerOrderReader{accountID: "A", placer: source}
				got, err := orderReader.GetOrders(context.Background(), "A")
				if account != "A" {
					require.ErrorContains(t, err, "payload account")
					require.Nil(t, got)
				} else {
					require.NoError(t, err)
					require.Len(t, got, 1)
				}
				require.Equal(t, 1, source.calls)
				trades := &t63AccountService{response: &accounts.TradesResponse{Trades: []*v1.AccountTrade{{AccountId: account, TradeId: "T"}}}}
				reader := brokerTradesReader{accountID: "A", svc: trades}
				events, err := reader.GetTrades(context.Background(), "A")
				if account != "A" {
					require.ErrorContains(t, err, "payload account")
					require.Nil(t, events)
				} else {
					require.NoError(t, err)
					require.Len(t, events, 1)
					require.Equal(t, "A", events[0].AccountID)
				}
				require.Equal(t, 1, trades.calls)
			})
		}
	})
	t.Run("AC_SEC_002", func(t *testing.T) {
		for generation := 0; generation < 2; generation++ {
			source := &t63OrderPlacer{accountID: "A", response: &orders.OrdersResponse{Orders: []*orders.OrderState{{OrderId: "state-only"}}}}
			reader := brokerOrderReader{accountID: "A", placer: source}
			got, err := reader.GetOrders(context.Background(), "A")
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, "state-only", got[0].ID)
			got, err = reader.GetOrders(context.Background(), "B")
			require.Error(t, err)
			require.Nil(t, got)
			require.Equal(t, 1, source.calls)
		}
	})
}

func t63R14BootstrapDB(t *testing.T) *sql.DB {
	t.Helper()
	base := testdb.URL(t)
	admin, err := sql.Open("postgres", t63DatabaseURL(t, base, "postgres"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	dsn, db := t63CreateRolloutDatabase(t, admin, base, "t63_bootstrap")
	t63RunOfflineCommand(t, "goose", "-dir", "../../migrations", "postgres", dsn, "up-to", "20261002000001")
	return db
}

type t63R14ConfigSource struct {
	files fstest.MapFS
	reads int
}

func (s *t63R14ConfigSource) Stat(path string) (fs.FileInfo, error) { return fs.Stat(s.files, path) }
func (s *t63R14ConfigSource) ReadDir(path string) ([]fs.DirEntry, error) {
	return fs.ReadDir(s.files, path)
}
func (s *t63R14ConfigSource) ReadFile(path string) ([]byte, error) {
	s.reads++
	return fs.ReadFile(s.files, path)
}
func t63R14ConfigSourceFor(bodies []string) *t63R14ConfigSource {
	source := &t63R14ConfigSource{files: fstest.MapFS{}}
	source.files["config"] = &fstest.MapFile{Mode: fs.ModeDir | 0700}
	for i, body := range bodies {
		source.files[fmt.Sprintf("config/%02d.yaml", i)] = &fstest.MapFile{Data: []byte(body), Mode: 0600}
	}
	return source
}
func t63R14CapturedLogger() (*zap.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	return zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(buf), zap.DebugLevel)), buf
}
func TestT63R11Bootstrap(t *testing.T) {
	t.Run("AC_OBS_004", t63R14SeedDiagnostics)
	t.Run("AC_ERR_013", t63R14BootstrapRetry)
	t.Run("AC_STATE_001", func(t *testing.T) {
		for _, status := range []store.RobotStatus{store.RobotStatusStopped, store.RobotStatusError, store.RobotStatusPendingStop, store.RobotStatusRunning} {
			t.Run(string(status), func(t *testing.T) { t63R14Lifecycle(t, status) })
		}
	})
	t.Run("AC_STATE_002", func(t *testing.T) { t63R14Lifecycle(t, store.RobotStatusTerminated) })
	ctx := context.Background()
	t.Run("AC_HAPPY_002", func(t *testing.T) {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprint(reverse), func(t *testing.T) {
				db := t63R14BootstrapDB(t)
				bodies := []string{t63RobotYAML("A", "one", 100), t63RobotYAML("A", "two", 200), t63RobotYAML("A", "one", 100), t63RobotYAML("B", "foreign", 300)}
				if reverse {
					for i, j := 0, len(bodies)-1; i < j; i, j = i+1, j-1 {
						bodies[i], bodies[j] = bodies[j], bodies[i]
					}
				}
				source := t63R14ConfigSourceFor(bodies)
				snapshot, err := trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", "A")
				require.NoError(t, err)
				require.Equal(t, 4, source.reads)
				// Синхронная граница Load→Apply: после неё источник уже предлагает другую версию.
				for path, file := range source.files {
					if strings.HasSuffix(path, ".yaml") {
						file.Data = []byte(t63RobotYAML("A", "injected", 999))
					}
				}
				logger, logs := t63R14CapturedLogger()
				service := trading_robot.NewRobotService("A", store.NewRobotStore(db))
				var journal []string
				require.NoError(t, applyRobotConfigs(ctx, logger, "A", snapshot, func(ctx context.Context, rc *trading_robot.RobotConfig) (*store.Robot, error) {
					journal = append(journal, rc.Name)
					return service.EnsureRunning(ctx, rc)
				}))
				require.Equal(t, []string{"one", "two"}, journal)
				require.Equal(t, 4, source.reads)
				require.Contains(t, logs.String(), "identical_duplicate")
				require.Contains(t, logs.String(), "foreign_account")
				rows, err := store.NewRobotStore(db).List(ctx, "A")
				require.NoError(t, err)
				require.Len(t, rows, 2)
				for _, r := range rows {
					require.Equal(t, "A", r.AccountID)
					require.NotEqual(t, "injected", r.Name)
					var config map[string]any
					require.NoError(t, json.Unmarshal(r.Config, &config))
					expected := 100.0
					if r.Name == "two" {
						expected = 200
					}
					require.Equal(t, expected, config["start_capital"])
				}
				foreign, err := store.NewRobotStore(db).List(ctx, "B")
				require.NoError(t, err)
				require.Empty(t, foreign)
			})
		}
	})
	for _, ac := range []string{"AC_EDGE_001", "AC_EDGE_002"} {
		t.Run(ac, func(t *testing.T) {
			db := t63R14BootstrapDB(t)
			rs := store.NewRobotStore(db)
			for _, account := range []string{"A", "B"} {
				_, err := rs.CreateOrGetByName(ctx, account, &store.Robot{Name: "old", StrategyType: "test", Symbol: "X", Exchange: "test", Status: store.RobotStatusRunning})
				require.NoError(t, err)
			}
			beforeA, err := rs.List(ctx, "A")
			require.NoError(t, err)
			beforeB, err := rs.List(ctx, "B")
			require.NoError(t, err)
			bodies := []string{}
			if ac == "AC_EDGE_002" {
				bodies = append(bodies, t63RobotYAML("B", "foreign", 100))
			}
			source := t63R14ConfigSourceFor(bodies)
			set, err := trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", "A")
			require.NoError(t, err)
			logger, logs := t63R14CapturedLogger()
			calls := 0
			require.NoError(t, applyRobotConfigs(ctx, logger, "A", set, func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error) { calls++; return nil, nil }))
			require.Zero(t, calls)
			require.Contains(t, logs.String(), "empty_selected")
			require.Contains(t, logs.String(), `"account":"A"`)
			if ac == "AC_EDGE_002" {
				require.Contains(t, logs.String(), "foreign_account")
			}
			afterA, err := rs.List(ctx, "A")
			require.NoError(t, err)
			afterB, err := rs.List(ctx, "B")
			require.NoError(t, err)
			require.Equal(t, beforeA, afterA)
			require.Equal(t, beforeB, afterB)
		})
	}
	t.Run("AC_CONF_002", func(t *testing.T) {
		db := t63R14BootstrapDB(t)
		ids := map[string]bool{}
		for _, account := range []string{"00123", "123", "AbC", "abc", "0"} {
			source := t63R14ConfigSourceFor([]string{t63RobotYAML(account, "same", 100)})
			set, err := trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", account)
			require.NoError(t, err)
			service := trading_robot.NewRobotService(account, store.NewRobotStore(db))
			require.NoError(t, applyRobotConfigs(ctx, zap.NewNop(), account, set, service.EnsureRunning))
			got, err := store.NewRobotStore(db).GetByName(ctx, account, "same")
			require.NoError(t, err)
			require.Equal(t, account, got.AccountID)
			require.False(t, ids[got.ID])
			ids[got.ID] = true
			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			require.Contains(t, string(encoded), account)
		}
		require.Len(t, ids, 5)
	})
	for _, ac := range []string{"AC_CONF_001", "AC_CONF_003", "AC_CONF_005"} {
		t.Run(ac, func(t *testing.T) {
			db := t63R14BootstrapDB(t)
			cases := []string{"", " A", "A ", "A B", "A\tB", "A\nB", "A\u00a0B"}
			if ac == "AC_CONF_005" {
				cases = []string{"", " name", "name ", strings.Repeat("я", 256)}
			}
			for _, value := range cases {
				t.Run(fmt.Sprintf("%q", value), func(t *testing.T) {
					account, name := "A", "valid"
					if ac == "AC_CONF_005" {
						name = value
					} else {
						account = value
					}
					source := t63R14ConfigSourceFor([]string{t63RobotYAML(account, name, 100)})
					_, err := trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", "A")
					require.Error(t, err)
					valid, err := trading_robot.NewRobotConfigLoader(t63R14ConfigSourceFor([]string{t63RobotYAML("A", "valid", 100)})).Load("config/*.yaml", "A")
					require.NoError(t, err)
					rc := valid.Configs()[0]
					rc.AccountID, rc.Name = account, name
					_, err = trading_robot.NewRobotService("A", store.NewRobotStore(db)).EnsureRunning(ctx, rc)
					require.Error(t, err)
					n, err := store.NewRobotStore(db).CountByAccount(ctx, "A")
					require.NoError(t, err)
					require.Zero(t, n)
				})
			}
			if ac == "AC_CONF_001" {
				_, err := trading_robot.NewRobotService("A", store.NewRobotStore(db)).EnsureRunning(ctx, nil)
				require.Error(t, err)
			}
			control := t63R14ConfigSourceFor([]string{t63RobotYAML("A", strings.Repeat("я", 255), 100)})
			set, err := trading_robot.NewRobotConfigLoader(control).Load("config/*.yaml", "A")
			require.NoError(t, err)
			require.NoError(t, applyRobotConfigs(ctx, zap.NewNop(), "A", set, trading_robot.NewRobotService("A", store.NewRobotStore(db)).EnsureRunning))
		})
	}
}

// Барьер завершённой реконсиляции доказывает отсутствие старта без sleep-oracle.
type t63R14TickMetrics struct {
	*monitoring.SupervisorMetrics
	tick chan struct{}
}

func (m *t63R14TickMetrics) Reconcile(result string, seconds float64) {
	m.SupervisorMetrics.Reconcile(result, seconds)
	select {
	case m.tick <- struct{}{}:
	default:
	}
}

type t63R14Runs struct {
	*trading_robot.RunManager
	acquires atomic.Int32
}

func (r *t63R14Runs) StartRun(ctx context.Context, id, owner string, ttl time.Duration, at time.Time) (*store.RobotRun, error) {
	r.acquires.Add(1)
	return r.RunManager.StartRun(ctx, id, owner, ttl, at)
}

type t63R14Runner struct {
	starts *atomic.Int32
	done   chan supervisor.RobotTermination
	once   sync.Once
	term   supervisor.RobotTermination
}

func (r *t63R14Runner) Start(_ context.Context, robot *store.Robot, runID string) error {
	r.term = supervisor.RobotTermination{RobotID: robot.ID, Symbol: robot.Symbol, RunID: runID}
	r.starts.Add(1)
	return nil
}
func (r *t63R14Runner) Stop(reason supervisor.TerminationReason, err error) {
	r.once.Do(func() { r.term.Reason, r.term.Err = reason, err; r.done <- r.term; close(r.done) })
}
func (r *t63R14Runner) Done() <-chan supervisor.RobotTermination { return r.done }
func (r *t63R14Runner) Errors() <-chan error                     { return nil }
func (r *t63R14Runner) HealthSnapshot() engine.HealthInfo        { return engine.HealthInfo{} }
func t63R14SupervisorTick(t *testing.T, db *sql.DB, service *trading_robot.RobotService, expected int32, check func()) {
	t.Helper()
	metrics := &t63R14TickMetrics{SupervisorMetrics: monitoring.NewMetrics(nil, nil, "A").NewSupervisorMetrics("A"), tick: make(chan struct{}, 1)}
	runs := &t63R14Runs{RunManager: trading_robot.NewRunManager("A", store.NewRobotRunStore(db))}
	var starts atomic.Int32
	s := supervisor.NewSupervisor(supervisor.SupervisorDeps{
		AccountID: "A", Robots: service, Runs: runs, Metrics: metrics, Interval: time.Millisecond, Graceful: time.Second, Logger: zap.NewNop(), InstanceID: "t63-bootstrap", LeaseTTL: time.Minute,
		NewRunner: func(*store.Robot) (supervisor.RobotRunner, error) {
			return &t63R14Runner{starts: &starts, done: make(chan supervisor.RobotTermination, 1)}, nil
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { finished <- s.Run(ctx) }()
	defer func() {
		cancel()
		select {
		case err := <-finished:
			require.NoError(t, err)
		case <-time.After(3 * time.Second):
			t.Error("supervisor не завершился")
		}
	}()
	select {
	case <-metrics.tick:
	case <-time.After(3 * time.Second):
		t.Fatal("не завершён первый tick")
	}
	require.Equal(t, expected, starts.Load())
	require.Equal(t, expected, runs.acquires.Load())
	check()
}
func t63R14Lifecycle(t *testing.T, status store.RobotStatus) {
	db := t63R14BootstrapDB(t)
	ctx := context.Background()
	robots := store.NewRobotStore(db)
	service := trading_robot.NewRobotService("A", robots)
	source := t63R14ConfigSourceFor([]string{t63RobotYAML("A", "same", 100)})
	set, err := trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", "A")
	require.NoError(t, err)
	original, err := service.EnsureRunning(ctx, set.Configs()[0])
	require.NoError(t, err)
	runs := store.NewRobotRunStore(db)
	history, err := runs.AcquireRun(ctx, "A", original.ID, "", 0, time.Now().UTC().Add(-time.Hour))
	require.NoError(t, err)
	require.NoError(t, runs.FinishRun(ctx, "A", history.ID, store.RobotRunStopped, nil, nil, time.Now().UTC()))
	before, err := runs.GetRunByID(ctx, "A", history.ID)
	require.NoError(t, err)
	require.NoError(t, robots.UpdateStatus(ctx, "A", original.ID, status, nil))
	logger, logs := t63R14CapturedLogger()
	require.NoError(t, applyRobotConfigs(ctx, logger, "A", set, service.EnsureRunning))
	expected := int32(0)
	desired := status
	if status == store.RobotStatusRunning || status == store.RobotStatusTerminated {
		expected = 1
		desired = store.RobotStatusRunning
	} else {
		require.Contains(t, logs.String(), `"account":"A"`)
		require.Contains(t, logs.String(), `"robot_id":"`+original.ID+`"`)
		require.Contains(t, logs.String(), `"status":"`+string(status)+`"`)
	}
	t63R14SupervisorTick(t, db, service, expected, func() {
		got, err := robots.GetByName(ctx, "A", "same")
		require.NoError(t, err)
		require.Equal(t, original.ID, got.ID)
		require.Equal(t, desired, got.Status)
		after, err := runs.GetRunByID(ctx, "A", history.ID)
		require.NoError(t, err)
		require.Equal(t, before, after)
	})
}

func t63R14BootstrapRetry(t *testing.T) {
	db := t63R14BootstrapDB(t)
	ctx := context.Background()
	service := trading_robot.NewRobotService("A", store.NewRobotStore(db))
	source := t63R14ConfigSourceFor([]string{t63RobotYAML("A", "first", 100), t63RobotYAML("A", "second", 200), t63RobotYAML("A", "third", 300)})
	loader := trading_robot.NewRobotConfigLoader(source)
	set, err := loader.Load("config/*.yaml", "A")
	require.NoError(t, err)
	_, err = db.Exec(`CREATE FUNCTION t63_reject_second() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.name='second' THEN RAISE EXCEPTION 'injected second registration'; END IF; RETURN NEW; END $$; CREATE TRIGGER t63_reject_second BEFORE INSERT ON robots FOR EACH ROW EXECUTE FUNCTION t63_reject_second()`)
	require.NoError(t, err)
	require.Error(t, applyRobotConfigs(ctx, zap.NewNop(), "A", set, service.EnsureRunning))
	first, err := store.NewRobotStore(db).GetByName(ctx, "A", "first")
	require.NoError(t, err)
	require.NotNil(t, first)
	count, err := store.NewRobotStore(db).CountByAccount(ctx, "A")
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	_, err = db.Exec(`DROP TRIGGER t63_reject_second ON robots; DROP FUNCTION t63_reject_second()`)
	require.NoError(t, err)
	// Наличие первой строки не отменяет новую полную валидацию.
	source.files["config/00.yaml"].Data = []byte(strings.ReplaceAll(t63RobotYAML("A", "first", 400), "FuturesUniversalClassic", "invalid"))
	_, err = loader.Load("config/*.yaml", "A")
	require.Error(t, err)
	unchanged, err := store.NewRobotStore(db).GetByID(ctx, "A", first.ID)
	require.NoError(t, err)
	require.Equal(t, first, unchanged)
	source.files["config/00.yaml"].Data = []byte(t63RobotYAML("A", "first", 400))
	reads := source.reads
	corrected, err := loader.Load("config/*.yaml", "A")
	require.NoError(t, err)
	require.Equal(t, reads+3, source.reads)
	require.NoError(t, applyRobotConfigs(ctx, zap.NewNop(), "A", corrected, service.EnsureRunning))
	t63R14SupervisorTick(t, db, service, 3, func() {
		current, err := store.NewRobotStore(db).GetByName(ctx, "A", "first")
		require.NoError(t, err)
		require.Equal(t, first.ID, current.ID)
		expected, err := corrected.Configs()[0].ConfigJSON()
		require.NoError(t, err)
		require.JSONEq(t, string(expected), string(current.Config))
		require.Equal(t, store.RobotStatusRunning, current.Status)
	})
}

func t63R14SeedDiagnostics(t *testing.T) {
	db := t63R14BootstrapDB(t)
	ctx := context.Background()
	service := trading_robot.NewRobotService("A", store.NewRobotStore(db))
	own := t63R14ConfigSourceFor([]string{t63RobotYAML("A", "local-name", 100)})
	set, err := trading_robot.NewRobotConfigLoader(own).Load("config/*.yaml", "A")
	require.NoError(t, err)
	robot, err := service.EnsureRunning(ctx, set.Configs()[0])
	require.NoError(t, err)
	require.NoError(t, store.NewRobotStore(db).UpdateStatus(ctx, "A", robot.ID, store.RobotStatusStopped, nil))
	before, err := store.NewRobotStore(db).GetByID(ctx, "A", robot.ID)
	require.NoError(t, err)
	for _, foreign := range []bool{false, true} {
		bodies := []string{}
		if foreign {
			bodies = append(bodies, t63RobotYAML("B", "foreign-name", 100))
		}
		empty, err := trading_robot.NewRobotConfigLoader(t63R14ConfigSourceFor(bodies)).Load("config/*.yaml", "A")
		require.NoError(t, err)
		logger, output := t63R14CapturedLogger()
		calls := 0
		ensure := func(ctx context.Context, rc *trading_robot.RobotConfig) (*store.Robot, error) {
			calls++
			return service.EnsureRunning(ctx, rc)
		}
		require.NoError(t, applyRobotConfigs(ctx, logger, "A", empty, ensure))
		require.Zero(t, calls)
		entries := map[string]map[string]any{}
		for _, line := range bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n")) {
			var entry map[string]any
			require.NoError(t, json.Unmarshal(line, &entry))
			entries[entry["reason"].(string)] = entry
		}
		require.Equal(t, "A", entries["empty_selected"]["account"])
		if foreign {
			require.Equal(t, "B", entries["foreign_account"]["account"])
			require.Equal(t, "foreign-name", entries["foreign_account"]["name"])
		}
	}
	logger, output := t63R14CapturedLogger()
	require.NoError(t, applyRobotConfigs(ctx, logger, "A", set, service.EnsureRunning))
	var entry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(output.Bytes()), &entry))
	require.Equal(t, "warn", entry["level"])
	require.Equal(t, "A", entry["account"])
	require.Equal(t, robot.ID, entry["robot_id"])
	require.Equal(t, "local-name", entry["robot_name"])
	require.Equal(t, "stopped", entry["status"])
	require.NotContains(t, output.String(), "зарегистрирован")
	after, err := store.NewRobotStore(db).GetByID(ctx, "A", robot.ID)
	require.NoError(t, err)
	require.Equal(t, before, after)
	count, err := store.NewRobotStore(db).CountByAccount(ctx, "B")
	require.NoError(t, err)
	require.Zero(t, count)
}
