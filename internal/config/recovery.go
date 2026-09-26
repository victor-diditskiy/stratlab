// recovery.go — конфигурация восстановления исполнений счёта (t-34, Доработка 3 / доработка 8.6):
// единый источник параметров bounded-окна ReconcileFromTrades (попытки/backoff/окно/лимит).
// Связь recovery_retry_budget ≤ grace — T-38/T-39; сами параметры конфигурируемые уже сейчас.
package config

import "time"

// RecoveryConfig — параметры bounded-окна восстановления исполнений (ReconcileFromTrades, AC-HAPPY.10).
// Единый источник параметров: значения по умолчанию применяются DefaultRecoveryConfig'ом (при 0 в конфиге).
type RecoveryConfig struct {
	// MaxAttempts — число попыток GetTrades в bounded-окне ретрая.
	MaxAttempts int
	// BackoffBase — начальный шаг backoff (экспоненциальный ×2).
	BackoffBase time.Duration
	// BackoffCap — потолок backoff-задержки между попытками.
	BackoffCap time.Duration
	// Window — окно запроса исполнений счёта (best-effort ~24 ч, треб. 16; повторы дедуплицируются по trade_id).
	Window time.Duration
	// Limit — лимит строк GetTrades (0 — брокерский дефолт).
	Limit int32
}

// DefaultRecoveryConfig возвращает параметры восстановления по умолчанию (прежние константы пакета position).
func DefaultRecoveryConfig() *RecoveryConfig {
	return &RecoveryConfig{
		MaxAttempts: 4,
		BackoffBase: 300 * time.Millisecond,
		BackoffCap:  8 * time.Second,
		Window:      24 * time.Hour,
		Limit:       1000,
	}
}

// Validate проверяет конфиг восстановления. Некорректные значения (<=0) — ошибка старта, не тихий дефолт.
func (c *RecoveryConfig) Validate() error {
	if c.MaxAttempts <= 0 {
		return errInvalidRecovery("recovery.max_attempts must be > 0")
	}
	if c.BackoffBase <= 0 {
		return errInvalidRecovery("recovery.backoff_base must be > 0")
	}
	if c.BackoffCap < c.BackoffBase {
		return errInvalidRecovery("recovery.backoff_cap must be >= backoff_base")
	}
	if c.Window <= 0 {
		return errInvalidRecovery("recovery.window must be > 0")
	}
	if c.Limit < 0 {
		return errInvalidRecovery("recovery.limit must be >= 0")
	}
	return nil
}

func errInvalidRecovery(msg string) error { return &recoveryConfigError{msg: msg} }

type recoveryConfigError struct{ msg string }

func (e *recoveryConfigError) Error() string { return e.msg }
