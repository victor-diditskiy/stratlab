package trading_system

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

type IdempotencyKeyRetriever interface {
	GenerateKey() (string, error)
}

// SimpleConfig хранит настройки для SimpleTS
type SimpleConfig struct {
	// Даты прогона
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // Дата начала прогона
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // Дата окончания прогона

	// Общие настройки
	CommissionRate     *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"`         // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"` // абсолютная комиссия за акцию
	Size               int64    `yaml:"size" scenario:"name=size,type=int64"`                                 // размер позиции в акциях
	DealType           string   `yaml:"deal_type"`                                                            // "long" или "short"
	RebalanceDays      int      `yaml:"rebalance_days" scenario:"name=rebalance_days,type=int"`               // интервал перебалансировки в днях
	EnableSavingDeals  bool     `yaml:"enable_saving_deals"`                                                  // Сохранять сделки в БД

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
	// Даты прогона
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // Дата начала прогона
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // Дата окончания прогона

	// Общие настройки
	StartCapital       *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`             // начальный капитал в рублях
	CommissionRate     *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"`         // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"` // абсолютная комиссия за акцию
	EnableSlippage     bool     `yaml:"enable_slippage"`                                                      // Включить расчёт проскальзывания
	EnableSavingDeals  bool     `yaml:"enable_saving_deals"`                                                  // Сохранять сделки в БД
	Size               int64    `yaml:"size" scenario:"name=size,type=int64"`                                 // размер позиции в акциях
	DealType           string   `yaml:"deal_type"`                                                            // "long" или "short"
	RebalanceDays      int      `yaml:"rebalance_days" scenario:"name=rebalance_days,type=int"`               // интервал перебалансировки в днях
	RiskFreeRate       *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`           // Безрисковая ставка (например, 0.10 = 10%)

	// Настройки Momentum
	MomentumRatio       string   `yaml:"momentum_ratio"`                                                     // "5/50", "10/100", "20/200"
	MinMomentumValue    *float64 `yaml:"min_momentum_value" scenario:"name=min_momentum_value,type=float64"` // Минимальное значение моментума для входа в позицию
	MaxMomentumValue    *float64 `yaml:"max_momentum_value" scenario:"name=max_momentum_value,type=float64"` // Максимальное значение моментума (опционально)
	TopN                int      `yaml:"top_n" scenario:"name=top_n,type=int"`                               // Количество топовых акций по моментуму (0 = все)
	UseVolatilityFilter bool     `yaml:"use_volatility_filter"`                                              // Фильтровать ли по волатильности
	MinVolume           int64    `yaml:"min_volume" scenario:"name=min_volume,type=int64"`                   // Минимальный объём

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
	// Даты прогона
	DateFrom time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // Дата начала прогона
	DateTo   time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // Дата окончания прогона

	// Общие настройки
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`                     // начальный капитал в рублях
	CommissionRate        *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"`                 // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`         // абсолютная комиссия за акцию
	MarginCommissionRate  *float64 `yaml:"margin_commission_rate" scenario:"name=margin_commission_rate,type=float64"`   // годовая маржинальная комиссия в % (1.0 = 100%)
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

	OpenPositionAfterWeekend   bool `yaml:"open_position_after_weekend"`   // Открыть позицию после выходных
	ClosePositionAfterWeekend  bool `yaml:"close_position_after_weekend"`  // Закрыть позицию после выходных
	ClosePositionBeforeWeekend bool `yaml:"close_position_before_weekend"` // Закрыть позицию до выходных

	// Чёрный список
	Blacklist []string `yaml:"blacklist"` // Список тикеров для исключения из анализа

	// Список полей для генерации ключа идемпотентности
	IdempotencyKey []string `yaml:"idempotencyKey"`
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

// DivFarmingLongConfig хранит настройки для DivFarmingLongTS (идентичен DivFarmingConfig)
type DivFarmingLongConfig DivFarmingConfig

// Validate проверяет корректность DivFarmingLongConfig
func (c *DivFarmingLongConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("div farming long config is nil")
	}

	if c.FilterByBroker != "" && c.FilterByBroker != "alfa" && c.FilterByBroker != "finam" {
		return fmt.Errorf("filter_by_broker must be 'alfa', 'finam', or empty")
	}

	if c.AllocationPerPosition != nil && (*c.AllocationPerPosition <= 0 || *c.AllocationPerPosition > 1) {
		return fmt.Errorf("allocation_per_position must be between 0 and 1")
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности
func (c *DivFarmingLongConfig) GenerateKey() (string, error) {
	return ((*DivFarmingConfig)(c)).GenerateKey()
}

// DivFarmingMomentumConfig хранит настройки для DivFarmingMomentumTS (идентичен DivFarmingConfig)
type DivFarmingMomentumConfig DivFarmingConfig

// Validate проверяет корректность DivFarmingMomentumConfig
func (c *DivFarmingMomentumConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("div farming momentum config is nil")
	}

	if c.FilterByBroker != "" && c.FilterByBroker != "alfa" && c.FilterByBroker != "finam" {
		return fmt.Errorf("filter_by_broker must be 'alfa', 'finam', or empty")
	}

	if c.AllocationPerPosition != nil && (*c.AllocationPerPosition <= 0 || *c.AllocationPerPosition > 1) {
		return fmt.Errorf("allocation_per_position must be between 0 and 1")
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности
func (c *DivFarmingMomentumConfig) GenerateKey() (string, error) {
	return ((*DivFarmingConfig)(c)).GenerateKey()
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *DivFarmingConfig) GenerateKey() (string, error) {
	if c == nil {
		return "", fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil
	}

	var parts []string

	for _, key := range c.IdempotencyKey {
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", err
		}
		if value == "" || value == "0" || value == "false" {
			continue
		}
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ";"), nil
}

// getFieldValue получает значение поля структуры по имени (с учётом вложенных структур через точку)
// Использует yaml-теги для поиска полей (date_from -> DateFrom)
func getFieldValue(obj interface{}, fieldPath string) (string, error) {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields := strings.Split(fieldPath, ".")
	for _, field := range fields {
		if val.Kind() != reflect.Struct {
			return "", fmt.Errorf("field %s is not a struct", fieldPath)
		}

		// Ищем поле по yaml-тегу
		fieldVal := findFieldByYamlTag(val, field)
		if !fieldVal.IsValid() {
			return "", fmt.Errorf("field %s not found", field)
		}

		val = fieldVal
	}

	return formatValue(val), nil
}

// findFieldByYamlTag ищет поле структуры по yaml-тегу
func findFieldByYamlTag(v reflect.Value, tag string) reflect.Value {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		if yamlTag == tag {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}

// formatValue преобразует reflect.Value в строку
func formatValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", v.Int())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%v", v.Float())
	case reflect.Bool:
		return fmt.Sprintf("%t", v.Bool())
	case reflect.Ptr:
		if v.IsNil() {
			return ""
		}
		return formatValue(v.Elem())
	default:
		return fmt.Sprintf("%v", v)
	}
}

// TimeConfig хранит настройки времени для входа/выхода
type TimeConfig struct {
	Hour   int `yaml:"hour"`
	Minute int `yaml:"minute"`
}

// FuturesSimpleConfig хранит настройки для FuturesSimpleTS
type FuturesSimpleConfig struct {
	// Общие настройки
	InstrumentType        string   `yaml:"instrument_type"`                                                              // Тип инструмента
	FutureName            *string  `yaml:"future_name"`                                                                  // Название фьючерса
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`                     // начальный капитал
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`         // абсолютная комиссия за контракт
	AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"` // аллокация на позицию
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`                                                          // Сохранять сделки в БД

	// Период
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // начальная дата
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // конечная дата

	// Временные окна
	StartWindowTime *TimeConfig `yaml:"start_window_time"` // начало окна входа
	EndWindowTime   *TimeConfig `yaml:"end_window_time"`   // конец окна входа
	OpenDealTime    *TimeConfig `yaml:"open_deal_time"`    // время входа в сделку
	CloseDealTime   *TimeConfig `yaml:"close_deal_time"`   // время выхода из сделки

	// Пороги
	LongThreshold  float64 `yaml:"long_threshold" scenario:"name=long_threshold,type=float64"`   // порог для входа в long
	ShortThreshold float64 `yaml:"short_threshold" scenario:"name=short_threshold,type=float64"` // порог для входа в short
}

// Validate проверяет корректность FuturesSimpleConfig
func (c *FuturesSimpleConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("futures simple config is nil")
	}

	if c.InstrumentType == "" {
		return fmt.Errorf("instrument type should be set")
	}

	if c.StartCapital == nil || *c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be greater than 0")
	}

	return nil
}
