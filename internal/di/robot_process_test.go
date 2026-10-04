package di

import (
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
)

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
