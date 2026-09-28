package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestSupervisorConfig_Defaults — запуск без явной установки параметров даёт рабочие дефолты (AC-HAPPY.18).
func TestSupervisorConfig_Defaults(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	require.NoError(t, cfg.Validate())
	require.Equal(t, 2*time.Second, cfg.IntervalReconcile)
	require.Equal(t, time.Second, cfg.RestartBackoffStep)
	require.Equal(t, 5*time.Minute, cfg.RestartBackoffMax)
	require.Equal(t, 5, cfg.RestartBackoffLimit)
	require.Equal(t, 60*time.Minute, cfg.RestartStableTTL) // t-37 R4/R11: T-дозаправка, дефолт 60м
	require.Equal(t, 120*time.Second, cfg.LeaseTTL)
}

// TestSupervisorConfig_ApplyYAML — переопределение дефолтов из YAML-блока (числа = секунды, строки = duration).
func TestSupervisorConfig_ApplyYAML(t *testing.T) {
	cfg := DefaultSupervisorConfig()

	data := []byte(`
interval_reconcile: 4
restart_backoff_step: 500ms
restart_backoff_max: "1m"
restart_backoff_limit: 3
restart_stable_ttl: "30m"
lease_ttl: 1200
`)
	require.NoError(t, cfg.ApplyYAML(data))
	require.NoError(t, cfg.Validate())

	require.Equal(t, 4*time.Second, cfg.IntervalReconcile)
	require.Equal(t, 500*time.Millisecond, cfg.RestartBackoffStep)
	require.Equal(t, time.Minute, cfg.RestartBackoffMax)
	require.Equal(t, 3, cfg.RestartBackoffLimit)
	require.Equal(t, 30*time.Minute, cfg.RestartStableTTL) // t-37: restart_stable_ttl применяется
	require.Equal(t, 1200*time.Second, cfg.LeaseTTL)
}

// TestSupervisorConfig_ApplyYAML_LeaseTTLString — lease_ttl строкой duration ("5m").
func TestSupervisorConfig_ApplyYAML_LeaseTTLString(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	require.NoError(t, cfg.ApplyYAML([]byte(`lease_ttl: "5m"`)))
	require.Equal(t, 5*time.Minute, cfg.LeaseTTL)

	// Невалидный lease_ttl → ошибка (дефолт не перезаписывается).
	cfg2 := DefaultSupervisorConfig()
	require.Error(t, cfg2.ApplyYAML([]byte("lease_ttl: abc\n")))
}

// TestSupervisorConfig_ApplyYAML_Partial — отсутствующие поля сохраняют дефолты.
func TestSupervisorConfig_ApplyYAML_Partial(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	require.NoError(t, cfg.ApplyYAML([]byte("interval_reconcile: 7\n")))
	require.NoError(t, cfg.Validate())

	require.Equal(t, 7*time.Second, cfg.IntervalReconcile)
	require.Equal(t, time.Second, cfg.RestartBackoffStep)  // дефолт сохранён
	require.Equal(t, 5, cfg.RestartBackoffLimit)           // дефолт сохранён
	require.Equal(t, 60*time.Minute, cfg.RestartStableTTL) // дефолт сохранён (t-37)
}

// TestSupervisorConfig_ApplyYAML_StableTTL_String — restart_stable_ttl строкой duration ("2h").
func TestSupervisorConfig_ApplyYAML_StableTTL_String(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	require.NoError(t, cfg.ApplyYAML([]byte(`restart_stable_ttl: "2h"`)))
	require.Equal(t, 2*time.Hour, cfg.RestartStableTTL)
}

// TestSupervisorConfig_Validate_Invalid — некорректные значения → ошибка, а не дефолт (AC-HAPPY.18).
func TestSupervisorConfig_Validate_Invalid(t *testing.T) {
	tests := []struct {
		name string
		mut  func(*SupervisorConfig)
	}{
		{"interval <= 0", func(c *SupervisorConfig) { c.IntervalReconcile = 0 }},
		{"step <= 0", func(c *SupervisorConfig) { c.RestartBackoffStep = -1 * time.Second }},
		{"max < step", func(c *SupervisorConfig) { c.RestartBackoffMax = c.RestartBackoffStep - time.Nanosecond }},
		{"limit < 0", func(c *SupervisorConfig) { c.RestartBackoffLimit = -1 }},
		// t-37 R11/AC-HAPPY.4/EDGE.5: restart_stable_ttl должен быть > 0.
		{"stable ttl = 0", func(c *SupervisorConfig) { c.RestartStableTTL = 0 }},
		{"stable ttl < 0", func(c *SupervisorConfig) { c.RestartStableTTL = -time.Minute }},
		// T-28: lease_ttl должен быть >= 3*interval_reconcile (req 10, AC-ERR.5).
		{"lease ttl < 3*interval", func(c *SupervisorConfig) { c.LeaseTTL = 3*c.IntervalReconcile - time.Nanosecond }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultSupervisorConfig()
			tt.mut(cfg)
			require.Error(t, cfg.Validate())
		})
	}
}

// TestSupervisorConfig_Validate_LeaseTTL_Boundary — граница ровно 3*interval проходит (AC-ERR.5).
func TestSupervisorConfig_Validate_LeaseTTL_Boundary(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	cfg.LeaseTTL = 3 * cfg.IntervalReconcile
	require.NoError(t, cfg.Validate())
}

// TestSupervisorConfig_ApplyYAML_InvalidDuration — неразбираемый duration → ошибка парсинга.
func TestSupervisorConfig_ApplyYAML_InvalidDuration(t *testing.T) {
	cfg := DefaultSupervisorConfig()
	require.Error(t, cfg.ApplyYAML([]byte("interval_reconcile: abc\n")))
}
