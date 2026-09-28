package config

import (
	"strconv"
	"time"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// SupervisorConfig — параметры цикла реконсиляции и авто-рестарта супервизора (R7.31/32, AC-HAPPY.18).
// Значения конфигурируемые с дефолтами; блок конфига процесса `supervisor:`.
// Блок `health:` (пороги staleness/ready) — в t-26, здесь НЕ реализуется.
type SupervisorConfig struct {
	// IntervalReconcile — период цикла реконсиляции желаемого состояния.
	IntervalReconcile time.Duration
	// RestartBackoffStep — начальный шаг экспоненциального backoff авто-рестарта.
	RestartBackoffStep time.Duration
	// RestartBackoffMax — потолок backoff-задержки.
	RestartBackoffMax time.Duration
	// RestartBackoffLimit — макс. последовательных crash-рестартов; превышение → error без авто-рестарта.
	RestartBackoffLimit int
	// RestartStableTTL — период непрерывной работы робота без аварийного терма, по достижении которого
	// бюджет авто-рестарта (RestartBackoffLimit) дозаправляется до N (t-37, R4, AC-HAPPY.4/AC-EDGE.1).
	// Дефолт 60 мин; в Validate должно быть > 0 (backward-compat: новое поле, существующие ключи не ломает).
	RestartStableTTL time.Duration
	// LeaseTTL — срок аренды run'а робота (T-28, req 10): должно быть >= 3*IntervalReconcile.
	// Дефолт 120s (окно простоя робота при take-over ≤ TTL + 1 тик).
	LeaseTTL time.Duration
}

// DefaultSupervisorConfig возвращает конфиг супервизора со значениями по умолчанию.
func DefaultSupervisorConfig() *SupervisorConfig {
	return &SupervisorConfig{
		IntervalReconcile:   2 * time.Second,
		RestartBackoffStep:  time.Second,
		RestartBackoffMax:   5 * time.Minute,
		RestartBackoffLimit: 5,
		RestartStableTTL:    60 * time.Minute,
		LeaseTTL:            120 * time.Second,
	}
}

// Validate проверяет конфиг. Некорректные значения (нулевые/отрицательные, max < step) — ошибка старта,
// а не тихий дефолт (AC-HAPPY.18).
func (c *SupervisorConfig) Validate() error {
	if c.IntervalReconcile <= 0 {
		return errors.Errorf("supervisor.interval_reconcile must be > 0, got %s", c.IntervalReconcile)
	}
	if c.LeaseTTL < 3*c.IntervalReconcile {
		return errors.Errorf("supervisor.lease_ttl (%s) must be >= 3*interval_reconcile (%s)",
			c.LeaseTTL, 3*c.IntervalReconcile)
	}
	if c.RestartBackoffStep <= 0 {
		return errors.Errorf("supervisor.restart_backoff_step must be > 0, got %s", c.RestartBackoffStep)
	}
	if c.RestartBackoffMax < c.RestartBackoffStep {
		return errors.Errorf("supervisor.restart_backoff_max (%s) must be >= step (%s)",
			c.RestartBackoffMax, c.RestartBackoffStep)
	}
	if c.RestartBackoffLimit < 0 {
		return errors.Errorf("supervisor.restart_backoff_limit must be >= 0, got %d", c.RestartBackoffLimit)
	}
	if c.RestartStableTTL <= 0 {
		return errors.Errorf("supervisor.restart_stable_ttl must be > 0, got %s", c.RestartStableTTL)
	}
	return nil
}

// rawDuration — time.Duration со YAML-поддержкой: принимает число (секунды) либо строку duration ("2s","5m").
type rawDuration struct{ time.Duration }

func (r *rawDuration) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return errors.Errorf("supervisor duration must be a scalar, got kind %d", value.Kind)
	}
	// Число — секунды; иначе пробуем строку duration ("500ms", "2s", "5m").
	if n, err := strconv.ParseFloat(value.Value, 64); err == nil {
		r.Duration = time.Duration(n * float64(time.Second))
		return nil
	}
	d, err := time.ParseDuration(value.Value)
	if err != nil {
		return errors.Wrapf(err, "invalid supervisor duration %q", value.Value)
	}
	r.Duration = d
	return nil
}

// rawSupervisorConfig — промежуточная YAML-структура для блока `supervisor:` (иные поля — дефолты из cfg).
type rawSupervisorConfig struct {
	IntervalReconcile   rawDuration `yaml:"interval_reconcile"`
	RestartBackoffStep  rawDuration `yaml:"restart_backoff_step"`
	RestartBackoffMax   rawDuration `yaml:"restart_backoff_max"`
	RestartBackoffLimit *int        `yaml:"restart_backoff_limit"`
	RestartStableTTL    rawDuration `yaml:"restart_stable_ttl"`
	LeaseTTL            rawDuration `yaml:"lease_ttl"`
}

// ApplyYAML переопределяет значения конфига из YAML-блока `supervisor:` (data — содержимое блока).
// Поля, отсутствующие в YAML, сохраняют текущие (дефолтные) значения.
func (c *SupervisorConfig) ApplyYAML(data []byte) error {
	var raw rawSupervisorConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return errors.Wrap(err, "failed to parse supervisor config")
	}
	if raw.IntervalReconcile.Duration != 0 {
		c.IntervalReconcile = raw.IntervalReconcile.Duration
	}
	if raw.RestartBackoffStep.Duration != 0 {
		c.RestartBackoffStep = raw.RestartBackoffStep.Duration
	}
	if raw.RestartBackoffMax.Duration != 0 {
		c.RestartBackoffMax = raw.RestartBackoffMax.Duration
	}
	if raw.RestartBackoffLimit != nil {
		c.RestartBackoffLimit = *raw.RestartBackoffLimit
	}
	if raw.RestartStableTTL.Duration != 0 {
		c.RestartStableTTL = raw.RestartStableTTL.Duration
	}
	if raw.LeaseTTL.Duration != 0 {
		c.LeaseTTL = raw.LeaseTTL.Duration
	}
	return nil
}
