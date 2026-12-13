package trading_system

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/filters"
	"gopkg.in/yaml.v3"
)

// FuturesSimpleConfig хранит настройки для FuturesSimpleTS
type FuturesSimpleConfig struct {
	// FilterMA — независимый тип MA фильтра; период общий с сигнальной MA.
	FilterMA string `yaml:"filter_ma,omitempty" json:"filter_ma,omitempty" scenario:"name=filter_ma,type=string"`
	// OpenFilter выбирает проверку входа ma_reversal; пустое имя отключает фильтрацию.
	OpenFilter   string `yaml:"open_filter,omitempty" json:"open_filter,omitempty" scenario:"name=open_filter,type=string"`
	FilterWindow int    `yaml:"filter_window,omitempty" json:"filter_window,omitempty" scenario:"name=filter_window,type=int"`

	LogicVariant           string `yaml:"logic_variant" json:"logic_variant" scenario:"name=logic_variant,type=string"`
	LogicRevision          int    `yaml:"logic_revision" json:"logic_revision" scenario:"name=logic_revision,type=int"`
	ClassicStrategyVersion string `yaml:"classic_strategy_version" json:"classic_strategy_version" scenario:"name=classic_strategy_version,type=string"`
	Version                string `yaml:"version" json:"version"`
	MovingAverageType      string `yaml:"moving_average_type" json:"moving_average_type" scenario:"name=moving_average_type,type=string"`
	MovingAveragePeriod    int    `yaml:"moving_average_period" json:"moving_average_period" scenario:"name=moving_average_period,type=int"`
	// Список полей для генерации ключа идемпотентности
	IdempotencyKey        []string `yaml:"idempotencyKey" json:"idempotencyKey,omitempty"`
	EnableSavingDeals     bool     `yaml:"enable_saving_deals" json:"enable_saving_deals" scenario:"name=enable_saving_deals,type=bool"`             // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution" json:"enable_saving_execution" scenario:"name=enable_saving_execution,type=bool"` // Сохранять executions в БД

	Label *string `yaml:"label" json:"label,omitempty" scenario:"name=label,type=string"`

	// Общие настройки
	InstrumentType        string   `yaml:"instrument_type" json:"instrument_type" scenario:"name=instrument_type,type=string"` // Тип инструмента
	StartCapital          float64  `yaml:"start_capital" json:"start_capital" scenario:"name=start_capital,type=float64"`      // начальный капитал
	RiskFreeRate          *float64 `yaml:"risk_free_rate" json:"risk_free_rate,omitempty" scenario:"name=risk_free_rate,type=float64"`
	AbsoluteCommission    float64  `yaml:"absolute_commission" json:"absolute_commission" scenario:"name=absolute_commission,type=float64"`             // абсолютная комиссия за контракт
	AllocationPerPosition float64  `yaml:"allocation_per_position" json:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"` // аллокация на позицию

	// Период
	DateFrom *time.Time `yaml:"date_from" json:"date_from,omitempty" scenario:"name=date_from,type=time.Time"` // начальная дата
	DateTo   *time.Time `yaml:"date_to" json:"date_to,omitempty" scenario:"name=date_to,type=time.Time"`       // конечная дата

	// Временные окна (минуты от начала дня)
	StartWindowTime int `yaml:"start_window_time" json:"start_window_time" scenario:"name=start_window_time,type=int"` // начало окна входа (минуты от 00:00)
	EndWindowTime   int `yaml:"end_window_time" json:"end_window_time" scenario:"name=end_window_time,type=int"`       // конец окна входа (минуты от 00:00)
	OpenDealTime    int `yaml:"open_deal_time" json:"open_deal_time" scenario:"name=open_deal_time,type=int"`          // время входа в сделку (минуты от 00:00)
	CloseDealTime   int `yaml:"close_deal_time" json:"close_deal_time" scenario:"name=close_deal_time,type=int"`       // время выхода из сделки (минуты от 00:00)

	// Пороги
	LongThreshold        float64 `yaml:"long_threshold" json:"long_threshold" scenario:"name=long_threshold,type=float64"`                     // порог для входа в long
	ShortThreshold       float64 `yaml:"short_threshold" json:"short_threshold" scenario:"name=short_threshold,type=float64"`                  // порог для входа в short
	ThresholdAlivePeriod int     `yaml:"threshold_alive_period" json:"threshold_alive_period" scenario:"name=threshold_alive_period,type=int"` // период жизни порога

	CloseBeforeWeekend bool `yaml:"close_before_weekend" json:"close_before_weekend" scenario:"name=close_before_weekend,type=bool"`
	// Досрочное закрытие перед неторговым днём: если на следующий календарный день торгов нет,
	// закрываем сделку в это время (минуты от 00:00, напр. 1350 = 22:30). 0 — фича выключена.
	CloseBeforeNonTradingDayTime int      `yaml:"close_before_non_trading_day_time" json:"close_before_non_trading_day_time" scenario:"name=close_before_non_trading_day_time,type=int"`
	TakeProfit                   *float64 `yaml:"take_profit" json:"take_profit,omitempty" scenario:"name=take_profit,type=float64"` //
	StopLoss                     *float64 `yaml:"stop_loss" json:"stop_loss,omitempty" scenario:"name=stop_loss,type=float64"`       //
}

// Clone создаёт независимый конфиг для параллельных сценариев.
func (c *FuturesSimpleConfig) Clone() *FuturesSimpleConfig {
	if c == nil {
		return nil
	}
	cloned := *c
	cloned.IdempotencyKey = append([]string(nil), c.IdempotencyKey...)
	if c.Label != nil {
		value := *c.Label
		cloned.Label = &value
	}
	if c.RiskFreeRate != nil {
		value := *c.RiskFreeRate
		cloned.RiskFreeRate = &value
	}
	if c.DateFrom != nil {
		value := *c.DateFrom
		cloned.DateFrom = &value
	}
	if c.DateTo != nil {
		value := *c.DateTo
		cloned.DateTo = &value
	}
	if c.TakeProfit != nil {
		value := *c.TakeProfit
		cloned.TakeProfit = &value
	}
	if c.StopLoss != nil {
		value := *c.StopLoss
		cloned.StopLoss = &value
	}
	return &cloned
}

// Validate проверяет корректность FuturesSimpleConfig
func (c *FuturesSimpleConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("futures simple config is nil")
	}

	c = c.Normalized()
	if err := ValidateFuturesSimpleLogic(c.LogicVariant, c.LogicRevision); err != nil {
		return err
	}
	if c.OpenFilter != "" && c.LogicVariant != "ma_reversal" {
		return fmt.Errorf("open_filter is supported only by ma_reversal")
	}
	if c.OpenFilter != "" && c.FilterMA != "sma" && c.FilterMA != "ema" {
		return fmt.Errorf("filter_ma must be sma or ema when open_filter is enabled")
	}
	if _, err := filters.New(c.OpenFilter, c.FilterWindow); err != nil {
		return err
	}
	if c.InstrumentType == "" {
		return fmt.Errorf("instrument type should be set")
	}
	if c.Version != "2" {
		return fmt.Errorf("FuturesSimple requires config version 2; update legacy config")
	}
	if c.OpenDealTime < 0 || c.OpenDealTime > 1439 || c.CloseDealTime < 0 || c.CloseDealTime > 1439 {
		return fmt.Errorf("deal times must be in 0..1439 MSK")
	}
	if c.DateFrom == nil || c.DateTo == nil || c.DateFrom.IsZero() || c.DateTo.IsZero() || !c.DateFrom.Before(*c.DateTo) {
		return fmt.Errorf("invalid date_from/date_to interval")
	}
	if c.LogicVariant == "ma_reversal" || c.LogicVariant == "last_day_reverse" || c.LogicVariant == "reverse_classic" {
		if c.MovingAverageType != "sma" && c.MovingAverageType != "ema" {
			return fmt.Errorf("moving_average_type must be sma or ema")
		}
		if c.MovingAveragePeriod <= 0 {
			return fmt.Errorf("moving_average_period must be positive")
		}
		if c.StartWindowTime != 0 || c.EndWindowTime != 0 || c.LongThreshold != 0 || c.ShortThreshold != 0 || c.ThresholdAlivePeriod != 0 || c.CloseBeforeWeekend || c.CloseBeforeNonTradingDayTime != 0 || c.TakeProfit != nil || c.StopLoss != nil {
			return fmt.Errorf("legacy FuturesSimple settings are incompatible with version 2")
		}
		if c.ClassicStrategyVersion != "" {
			return fmt.Errorf("classic_strategy_version requires daily_window")
		}
	} else {
		if c.MovingAverageType != "" || c.MovingAveragePeriod != 0 {
			return fmt.Errorf("moving average settings require ma_reversal")
		}
		if c.StartWindowTime < 0 || c.StartWindowTime > 1439 || c.EndWindowTime < 0 || c.EndWindowTime > 1439 {
			return fmt.Errorf("window times must be in 0..1439")
		}
		if c.ThresholdAlivePeriod != 0 || c.CloseBeforeNonTradingDayTime != 0 {
			return fmt.Errorf("daily_window/1 does not implement threshold lifetime or non-trading-day time")
		}
		for _, v := range []float64{c.LongThreshold, c.ShortThreshold} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("threshold must be finite")
			}
		}
		for _, v := range []*float64{c.TakeProfit, c.StopLoss} {
			if v != nil && (math.IsNaN(*v) || math.IsInf(*v, 0)) {
				return fmt.Errorf("TP/SL must be finite")
			}
		}
	}
	for _, value := range []float64{c.StartCapital, c.AllocationPerPosition} {
		if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("capital/allocation must be finite and positive")
		}
	}
	if c.AbsoluteCommission < 0 || math.IsNaN(c.AbsoluteCommission) || math.IsInf(c.AbsoluteCommission, 0) {
		return fmt.Errorf("absolute_commission must be finite and nonnegative")
	}

	if c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be greater than 0")
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *FuturesSimpleConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}
	if err := c.Validate(); err != nil {
		return "", nil, err
	}

	c = c.Normalized()
	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string

	params, err := effectiveResultConfig(c)
	if err != nil {
		return "", nil, err
	}
	if c.LogicVariant == "reverse_classic" {
		delete(params, "open_deal_time")
		delete(params, "close_deal_time")
	}
	if c.Label != nil {
		params["label"] = *c.Label
	}
	parts = append(parts, fmt.Sprintf("logic_variant=%s", c.LogicVariant), fmt.Sprintf("logic_revision=%d", c.LogicRevision))
	if c.OpenFilter != "" {
		parts = append(parts, "open_filter="+c.OpenFilter, fmt.Sprintf("filter_window=%d", c.FilterWindow), "filter_ma="+c.FilterMA)
	}
	for _, key := range c.IdempotencyKey {
		if key == "open_filter" || key == "filter_window" || key == "filter_ma" {
			continue
		}
		if c.LogicVariant == "reverse_classic" && (key == "open_deal_time" || key == "close_deal_time") {
			continue
		}
		if key == "logic_variant" || key == "logic_revision" {
			continue
		}
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)

		untypedValue, err := getFieldValueV2(c, key)
		if err != nil {
			return "", nil, err
		}

		params[key] = untypedValue
	}

	return strings.Join(parts, ";"), params, nil
}

// LoadFuturesSimpleConfig загружает FuturesSimpleConfig из файла
func LoadFuturesSimpleConfig(path string) (*FuturesSimpleConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config FuturesSimpleConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}
	return config.Normalized(), nil
}

// Normalized возвращает независимый канонический конфиг без изменения исходного.
func (c *FuturesSimpleConfig) Normalized() *FuturesSimpleConfig {
	n := c.Clone()
	if n == nil {
		return nil
	}
	if n.Version == "2" && n.LogicVariant == "" && n.LogicRevision == 0 {
		n.LogicVariant, n.LogicRevision = "ma_reversal", 1
	}
	if n.LogicVariant == "daily_window" && n.ClassicStrategyVersion == "" {
		n.ClassicStrategyVersion = "1"
	}
	// При отсутствии фильтра окно не влияет на торговлю и identity.
	if n.OpenFilter == "" {
		n.FilterWindow = 0
		n.FilterMA = ""
	}
	// Эти поля не участвуют ни в торговле, ни в identity reverse_classic.
	if n.LogicVariant == "reverse_classic" {
		n.OpenDealTime, n.CloseDealTime = 0, 0
	}
	return n
}

// ClassicConfig отображает параметры daily_window на общий алгоритм Classic.
func (c *FuturesSimpleConfig) ClassicConfig() FuturesUniversalClassicConfig {
	return FuturesUniversalClassicConfig{
		Version: c.ClassicStrategyVersion, InstrumentType: c.InstrumentType,
		StartCapital: c.StartCapital, RiskFreeRate: c.RiskFreeRate,
		AbsoluteCommission: c.AbsoluteCommission, AllocationPerPosition: c.AllocationPerPosition,
		DateFrom: c.DateFrom, DateTo: c.DateTo, StartWindowTime: c.StartWindowTime,
		EndWindowTime: c.EndWindowTime, OpenDealTime: c.OpenDealTime, CloseDealTime: c.CloseDealTime,
		LongThreshold: c.LongThreshold, ShortThreshold: c.ShortThreshold,
		CloseBeforeWeekend: c.CloseBeforeWeekend, TakeProfit: c.TakeProfit, StopLoss: c.StopLoss,
	}
}

// ValidateFuturesSimpleLogic проверяет поддерживаемую пару варианта и ревизии.
func ValidateFuturesSimpleLogic(variant string, revision int) error {
	if revision == 1 && (variant == "ma_reversal" || variant == "last_day_reverse" || variant == "reverse_classic" || variant == "daily_window") {
		return nil
	}
	return fmt.Errorf("unknown FuturesSimple logic %q revision %d", variant, revision)
}
