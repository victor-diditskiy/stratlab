// recovery_test.go — юнит-тесты конфига восстановления исполнений (t-34/8.6, Доработка 3): дефолты и
// валидация bounded-окна ReconcileFromTrades (попытки/backoff/окно/лимит). Единый источник параметров;
// параметры переопределяются конфигом без пересборки кода.
package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestDefaultRecoveryConfig — дефолты bounded-окна восстановления (прежние константы пакета position).
func TestDefaultRecoveryConfig(t *testing.T) {
	c := DefaultRecoveryConfig()
	require.Equal(t, 4, c.MaxAttempts)
	require.Equal(t, 300*time.Millisecond, c.BackoffBase)
	require.Equal(t, 8*time.Second, c.BackoffCap)
	require.Equal(t, 24*time.Hour, c.Window)
	require.Equal(t, int32(1000), c.Limit)
	require.NoError(t, c.Validate())
}

// TestRecoveryConfig_Validate — валидация единого источника; некорректные значения (<=0) — ошибка старта,
// не тихий дефолт.
func TestRecoveryConfig_Validate(t *testing.T) {
	good := DefaultRecoveryConfig()

	cases := []struct {
		name string
		mut  func(*RecoveryConfig)
	}{
		{"max_attempts <= 0", func(c *RecoveryConfig) { c.MaxAttempts = 0 }},
		{"backoff_base <= 0", func(c *RecoveryConfig) { c.BackoffBase = 0 }},
		{"backoff_cap < base", func(c *RecoveryConfig) { c.BackoffCap = c.BackoffBase - time.Millisecond }},
		{"window <= 0", func(c *RecoveryConfig) { c.Window = 0 }},
		{"limit < 0", func(c *RecoveryConfig) { c.Limit = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := *good
			tc.mut(&c)
			require.Error(t, c.Validate(), "некорректные значения recovery — ошибка старта")
		})
	}
	require.NoError(t, good.Validate(), "дефолт валиден")
}

// TestRecoveryConfig_Overridable — параметры переопределяются конфигом (8.6): значение из конфига
// приоритетно, замена возможна без пересборки кода (источник — конфиг, а не константы).
func TestRecoveryConfig_Overridable(t *testing.T) {
	c := DefaultRecoveryConfig()
	c.MaxAttempts = 10
	c.BackoffBase = 100 * time.Millisecond
	c.Window = 6 * time.Hour
	require.NoError(t, c.Validate())
	require.Equal(t, 10, c.MaxAttempts)
	require.Equal(t, 100*time.Millisecond, c.BackoffBase)
	require.Equal(t, 6*time.Hour, c.Window)
}
