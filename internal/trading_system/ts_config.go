package trading_system

import (
	"fmt"
	"time"
)

// SimpleConfig хранит настройки для SimpleTS
type SimpleConfig struct {
	// Общие настройки
	CommissionRate     *float64 `yaml:"commission_rate"`     // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission"` // абсолютная комиссия за акцию
	Size               int64    `yaml:"size"`                // размер позиции в акциях
	DealType           string   `yaml:"deal_type"`           // "long" или "short"
	RebalanceDays      int      `yaml:"rebalance_days"`      // интервал перебалансировки в днях
	EnableSavingDeals  bool     `yaml:"enable_saving_deals"` // Сохранять сделки в БД

	// Настройки SimpleTS
	Tickers []string `yaml:"tickers"` // Список тикеров для торговли
}

// Validate проверяет корректность SimpleConfig
func (c *SimpleConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("simple config is nil")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.RebalanceDays <= 0 {
		return fmt.Errorf("rebalance days must be greater than 0")
	}

	if c.DealType != "long" && c.DealType != "short" {
		return fmt.Errorf("deal type must be 'long' or 'short'")
	}

	if len(c.Tickers) == 0 {
		return fmt.Errorf("at least one ticker must be specified")
	}

	return nil
}

// MomentumConfig хранит настройки для MomentumTS
type MomentumConfig struct {
	// Общие настройки
	StartCapital       *float64 `yaml:"start_capital"`       // начальный капитал в рублях
	CommissionRate     *float64 `yaml:"commission_rate"`     // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission"` // абсолютная комиссия за акцию
	EnableSlippage     bool     `yaml:"enable_slippage"`     // Включить расчёт проскальзывания
	EnableSavingDeals  bool     `yaml:"enable_saving_deals"` // Сохранять сделки в БД
	Size               int64    `yaml:"size"`                // размер позиции в акциях
	DealType           string   `yaml:"deal_type"`           // "long" или "short"
	RebalanceDays      int      `yaml:"rebalance_days"`      // интервал перебалансировки в днях
	RiskFreeRate       *float64 `yaml:"risk_free_rate"`      // Безрисковая ставка (например, 0.10 = 10%)

	// Настройки Momentum
	MomentumRatio       string   `yaml:"momentum_ratio"`        // "5/50", "10/100", "20/200"
	MinMomentumValue    *float64 `yaml:"min_momentum_value"`    // Минимальное значение моментума для входа в позицию
	MaxMomentumValue    *float64 `yaml:"max_momentum_value"`    // Максимальное значение моментума (опционально)
	TopN                int      `yaml:"top_n"`                 // Количество топовых акций по моментуму (0 = все)
	UseVolatilityFilter bool     `yaml:"use_volatility_filter"` // Фильтровать ли по волатильности
	MinVolume           int64    `yaml:"min_volume"`            // Минимальный объём

	// Настройки цены
	UsedPriceTimeShift string `yaml:"used_price_time_shift"` // Сдвиг времени для получения ближайшей цены (например, "1m", "1h")

	// Чёрный список
	Blacklist []string `yaml:"blacklist"` // Список тикеров для исключения из торговли
}

// Validate проверяет корректность MomentumConfig
func (c *MomentumConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("momentum config is nil")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.RebalanceDays <= 0 {
		return fmt.Errorf("rebalance days must be greater than 0")
	}

	if c.DealType != "long" && c.DealType != "short" {
		return fmt.Errorf("deal type must be 'long' or 'short'")
	}

	if c.MomentumRatio != "5/50" && c.MomentumRatio != "10/100" && c.MomentumRatio != "20/200" {
		return fmt.Errorf("momentum ratio must be '5/50', '10/100', or '20/200'")
	}

	if c.MaxMomentumValue != nil && *c.MaxMomentumValue < *c.MinMomentumValue {
		return fmt.Errorf("maximum momentum value cannot be less than minimum momentum value")
	}

	if c.TopN < 0 {
		return fmt.Errorf("top N cannot be negative")
	}

	return nil
}

// DivFarmingConfig хранит настройки для DivFarmingTS
type DivFarmingConfig struct {
	// Общие настройки
	StartCapital          *float64 `yaml:"start_capital"`                                                                // начальный капитал в рублях
	CommissionRate        *float64 `yaml:"commission_rate"`                                                              // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission    *float64 `yaml:"absolute_commission"`                                                          // абсолютная комиссия за акцию
	MarginCommissionRate  *float64 `yaml:"margin_commission_rate"`                                                       // годовая маржинальная комиссия в % (1.0 = 100%)
	AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"` // аллокация на позицию (0.50 = 50%)
	FilterByBroker        string   `yaml:"filter_by_broker"`                                                             // фильтр по брокеру: "alfa" или "finam"
	OpenAfterCutOffDays   int64    `yaml:"open_after_cut_off_days" scenario:"name=open_after_cut_off_days,type=int64"`   // Открытие позиции через n дней после отсечки
	KeepPeriod            int64    `yaml:"keep_period" scenario:"name=keep_period,type=int64"`                           // Период удержания позиции в днях
	EntryCandle           int      `yaml:"entry_candle" scenario:"name=entry_candle,type=int"`                           // Номер свечи входа
	ExitCandle            int      `yaml:"exit_candle" scenario:"name=exit_candle,type=int"`                             // Номер свечи выхода
	EnableSlippage        bool     `yaml:"enable_slippage"`                                                              // Включить расчёт проскальзывания
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`                                                          // Сохранять сделки в БД

	// Держать позицию, если 0 день убыточен. Требуется, чтобы keep_period > 0
	KeepPositionIf0DayIsNegative bool `yaml:"keep_position_if_0_day_is_negative"`
	// Пропускаем утреннюю сессию для открытия позиции
	SkipMorningSession bool `yaml:"skip_morning_session"`
	// Входим только в утреннюю сессию
	OnlyMorningSession bool `yaml:"only_morning_session"`

	// Чёрный список
	Blacklist []string `yaml:"blacklist"` // Список тикеров для исключения из анализа
}

// Validate проверяет корректность DivFarmingConfig
func (c *DivFarmingConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("div farming config is nil")
	}

	if c.FilterByBroker != "" && c.FilterByBroker != "alfa" && c.FilterByBroker != "finam" {
		return fmt.Errorf("filter_by_broker must be 'alfa', 'finam', or empty")
	}

	if c.AllocationPerPosition != nil && (*c.AllocationPerPosition <= 0 || *c.AllocationPerPosition > 1) {
		return fmt.Errorf("allocation_per_position must be between 0 and 1")
	}

	return nil
}

// TimeConfig хранит настройки времени для входа/выхода
type TimeConfig struct {
	Hour   int `yaml:"hour"`
	Minute int `yaml:"minute"`
}

// FuturesSimpleConfig хранит настройки для FuturesSimpleTS
type FuturesSimpleConfig struct {
	// Общие настройки

	FutureName            *string  `yaml:"future_name"`             // Название фьючерса
	StartCapital          *float64 `yaml:"start_capital"`           // начальный капитал
	AbsoluteCommission    *float64 `yaml:"absolute_commission"`     // абсолютная комиссия за контракт
	AllocationPerPosition *float64 `yaml:"allocation_per_position"` // аллокация на позицию
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`     // Сохранять сделки в БД

	// Период
	DateFrom *time.Time `yaml:"date_from"` // начальная дата
	DateTo   *time.Time `yaml:"date_to"`   // конечная дата

	// Временные окна
	StartWindowTime *TimeConfig `yaml:"start_window_time"` // начало окна входа
	EndWindowTime   *TimeConfig `yaml:"end_window_time"`   // конец окна входа
	OpenDealTime    *TimeConfig `yaml:"open_deal_time"`    // время входа в сделку
	CloseDealTime   *TimeConfig `yaml:"close_deal_time"`   // время выхода из сделки

	// Пороги
	LongThreshold  float64 `yaml:"long_threshold"`  // порог для входа в long
	ShortThreshold float64 `yaml:"short_threshold"` // порог для входа в short
}

// Validate проверяет корректность FuturesSimpleConfig
func (c *FuturesSimpleConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("futures simple config is nil")
	}

	if c.FutureName == nil {
		return fmt.Errorf("future name should be set")
	}

	if c.StartCapital == nil || *c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be greater than 0")
	}

	return nil
}
