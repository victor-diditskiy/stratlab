package config

import (
	"time"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// HealthConfig — параметры наблюдаемости/здоровья (t-26): пороги staleness/ready, TTL кэша
// торгового расписания, окно прогрева робота и период пересчёта process-агрегата.
// Значения конфигурируемые с дефолтами; блок конфига процесса `health:` (треб. G.22).
// Живёт рядом с SupervisorConfig (тот же механизм парсинга/валидации).
type HealthConfig struct {
	// PriceStalenessThreshold — порог staleness цен в торговую сессию (превышение → робот «слеп»).
	PriceStalenessThreshold time.Duration
	// ReadyFatalWindow — окно удержания «нет фатальных» ошибок для готовности робота.
	ReadyFatalWindow time.Duration
	// ScheduleCacheTTL — TTL кэша торгового расписания (не на каждый тик/скрейп).
	ScheduleCacheTTL time.Duration
	// BootstrapWindow — окно прогрева робота при HealthSnapshot.LastProcessedAt == zero
	// (робот не помечается sick по времени в этом окне).
	BootstrapWindow time.Duration
	// HealthInterval — период пересчёта process-агрегата/свежести (дефолт — интервал реконсиляции).
	HealthInterval time.Duration
}

// DefaultHealthConfig возвращает конфиг здоровья со значениями по умолчанию (треб. G.22).
func DefaultHealthConfig() *HealthConfig {
	return &HealthConfig{
		PriceStalenessThreshold: 5 * time.Minute,
		ReadyFatalWindow:        time.Minute,
		ScheduleCacheTTL:        5 * time.Minute,
		BootstrapWindow:         2 * time.Minute,
		// По умолчанию совпадает с интервалом реконсиляции супервизора (2s).
		HealthInterval: 2 * time.Second,
	}
}

// Validate проверяет конфиг. Некорректные значения (<=0) — ошибка старта, а не тихий дефолт
// (по аналогии с supervisor.Validate / AC-HAPPY.9, AC-EDGE.5).
func (c *HealthConfig) Validate() error {
	if c.PriceStalenessThreshold <= 0 {
		return errors.Errorf("health.price_staleness_threshold must be > 0, got %s", c.PriceStalenessThreshold)
	}
	if c.ReadyFatalWindow <= 0 {
		return errors.Errorf("health.ready_fatal_window must be > 0, got %s", c.ReadyFatalWindow)
	}
	if c.ScheduleCacheTTL <= 0 {
		return errors.Errorf("health.schedule_cache_ttl must be > 0, got %s", c.ScheduleCacheTTL)
	}
	if c.BootstrapWindow <= 0 {
		return errors.Errorf("health.bootstrap_window must be > 0, got %s", c.BootstrapWindow)
	}
	if c.HealthInterval <= 0 {
		return errors.Errorf("health.health_interval must be > 0, got %s", c.HealthInterval)
	}
	return nil
}

// rawHealthConfig — промежуточная YAML-структура для блока `health:` (отсутствующие поля
// сохраняют текущие/дефолтные значения).
type rawHealthConfig struct {
	PriceStalenessThreshold rawDuration `yaml:"price_staleness_threshold"`
	ReadyFatalWindow        rawDuration `yaml:"ready_fatal_window"`
	ScheduleCacheTTL        rawDuration `yaml:"schedule_cache_ttl"`
	BootstrapWindow         rawDuration `yaml:"bootstrap_window"`
	HealthInterval          rawDuration `yaml:"health_interval"`
}

// ApplyYAML переопределяет значения конфига из YAML-блока `health:` (data — содержимое блока).
// Поля, отсутствующие в YAML, сохраняют текущие (дефолтные) значения.
func (c *HealthConfig) ApplyYAML(data []byte) error {
	var raw rawHealthConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return errors.Wrap(err, "failed to parse health config")
	}
	if raw.PriceStalenessThreshold.Duration != 0 {
		c.PriceStalenessThreshold = raw.PriceStalenessThreshold.Duration
	}
	if raw.ReadyFatalWindow.Duration != 0 {
		c.ReadyFatalWindow = raw.ReadyFatalWindow.Duration
	}
	if raw.ScheduleCacheTTL.Duration != 0 {
		c.ScheduleCacheTTL = raw.ScheduleCacheTTL.Duration
	}
	if raw.BootstrapWindow.Duration != 0 {
		c.BootstrapWindow = raw.BootstrapWindow.Duration
	}
	if raw.HealthInterval.Duration != 0 {
		c.HealthInterval = raw.HealthInterval.Duration
	}
	return nil
}
