package trading_system

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type IdempotencyKeyRetriever interface {
	GenerateKey() (string, map[string]interface{}, error)
}

// SimpleConfig хранит настройки для SimpleTS
type SimpleConfig struct {
	// Даты прогона
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // Дата начала прогона
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // Дата окончания прогона

	// Общие настройки
	CommissionRate        *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"` // относительная комиссия в % (1.0 = 100%)
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`
	RiskFreeRate          *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"` // абсолютная комиссия за акцию
	Size                  int64    `yaml:"size" scenario:"name=size,type=int64"`                                 // размер позиции в акциях
	DealType              string   `yaml:"deal_type"`                                                            // "long" или "short"
	RebalanceDays         int      `yaml:"rebalance_days" scenario:"name=rebalance_days,type=int"`               // интервал перебалансировки в днях
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`                                                  // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution"`                                              // Сохранять executions в БД
	IdempotencyKey        []string `yaml:"idempotencyKey"`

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
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"`             // начальный капитал в рублях
	CommissionRate        *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"`         // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"` // абсолютная комиссия за акцию
	EnableSlippage        bool     `yaml:"enable_slippage"`                                                      // Включить расчёт проскальзывания
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`                                                  // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution"`                                              // Сохранять executions в БД
	IdempotencyKey        []string `yaml:"idempotencyKey"`
	Size                  int64    `yaml:"size" scenario:"name=size,type=int64"`                       // размер позиции в акциях
	DealType              string   `yaml:"deal_type"`                                                  // "long" или "short"
	RebalanceDays         int      `yaml:"rebalance_days" scenario:"name=rebalance_days,type=int"`     // интервал перебалансировки в днях
	RiskFreeRate          *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"` // Безрисковая ставка (например, 0.10 = 10%)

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
	StartCapital               *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"` // начальный капитал в рублях
	RiskFreeRate               *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`
	CommissionRate             *float64 `yaml:"commission_rate" scenario:"name=commission_rate,type=float64"`                          // относительная комиссия в % (1.0 = 100%)
	AbsoluteCommission         *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`                  // абсолютная комиссия за акцию
	MarginCommissionRate       *float64 `yaml:"margin_commission_rate" scenario:"name=margin_commission_rate,type=float64"`            // годовая маржинальная комиссия в % (1.0 = 100%)
	MarginCommissionAlfaBroker bool     `yaml:"margin_commission_alfa_broker" scenario:"name=margin_commission_alfa_broker,type=bool"` // использовать тарифы Alfa для маржинальной комиссии
	AllocationPerPosition      *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"`          // аллокация на позицию (0.50 = 50%)
	FilterByBroker             string   `yaml:"filter_by_broker"`                                                                      // фильтр по брокеру: "alfa" или "finam"
	OpenAfterCutOffDays        int64    `yaml:"open_after_cut_off_days" scenario:"name=open_after_cut_off_days,type=int64"`            // Открытие позиции через n дней после отсечки
	KeepPeriod                 int64    `yaml:"keep_period" scenario:"name=keep_period,type=int64"`                                    // Период удержания позиции в днях
	EntryCandle                int      `yaml:"entry_candle" scenario:"name=entry_candle,type=int"`                                    // Номер свечи входа
	ExitCandle                 int      `yaml:"exit_candle" scenario:"name=exit_candle,type=int"`                                      // Номер свечи выхода
	EnableSlippage             bool     `yaml:"enable_slippage" scenario:"name=enable_slippage,type=bool"`                             // Включить расчёт проскальзывания
	EnableSavingDeals          bool     `yaml:"enable_saving_deals" scenario:"name=enable_saving_deals,type=bool"`                     // Сохранять сделки в БД
	EnableSavingExecution      bool     `yaml:"enable_saving_execution" scenario:"name=enable_saving_execution,type=bool"`             // Сохранять executions в БД

	// Держать позицию, если 0 день убыточен. Требуется, чтобы keep_period > 0
	KeepPositionIf0DayIsNegative bool `yaml:"keep_position_if_0_day_is_negative" scenario:"name=keep_position_if_0_day_is_negative,type=bool"`
	// Пропускаем утреннюю сессию для открытия позиции
	SkipMorningSession bool `yaml:"skip_morning_session" scenario:"name=skip_morning_session,type=bool"`
	// Входим только в утреннюю сессию
	OnlyMorningSession bool `yaml:"only_morning_session" scenario:"name=only_morning_session,type=bool"`

	OpenPositionAfterWeekend   bool `yaml:"open_position_after_weekend" scenario:"name=open_position_after_weekend,type=bool"`     // Открыть позицию после выходных
	ClosePositionAfterWeekend  bool `yaml:"close_position_after_weekend" scenario:"name=close_position_after_weekend,type=bool"`   // Закрыть позицию после выходных
	ClosePositionBeforeWeekend bool `yaml:"close_position_before_weekend" scenario:"name=close_position_before_weekend,type=bool"` // Закрыть позицию до выходных

	AlignPositionByAlfaTariff               bool    `yaml:"align_position_by_alfa_tariff" scenario:"name=align_position_by_alfa_tariff,type=bool"`                                    // Закрыть позицию до выходных
	ChangePositionSizeByAlfaTariffThreshold float64 `yaml:"change_position_size_by_alfa_tariff_threshold" scenario:"name=change_position_size_by_alfa_tariff_threshold,type=float64"` // Порог изменения позиции относительно тарифов альфы

	DivSizeFrom    *float64 `yaml:"div_size_from" scenario:"name=div_size_from,type=float64"`
	DivSizeTo      *float64 `yaml:"div_size_to" scenario:"name=div_size_to,type=float64"`
	CutOffByProfit *float64 `yaml:"cut_off_by_profit" scenario:"name=cut_off_by_profit,type=float64"`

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
func (c *DivFarmingLongConfig) GenerateKey() (string, map[string]interface{}, error) {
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
func (c *DivFarmingMomentumConfig) GenerateKey() (string, map[string]interface{}, error) {
	return ((*DivFarmingConfig)(c)).GenerateKey()
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *DivFarmingConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string

	for _, key := range c.IdempotencyKey {
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ";"), nil, nil
}

// GenerateKey реализует единый контракт ключа для SimpleConfig.
func (c *SimpleConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}
	return generateConfigKey(c, c.IdempotencyKey)
}

// GenerateKey реализует единый контракт ключа для MomentumConfig.
func (c *MomentumConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}
	return generateConfigKey(c, c.IdempotencyKey)
}

func generateConfigKey(config interface{}, fields []string) (string, map[string]interface{}, error) {
	if config == nil {
		return "", nil, fmt.Errorf("config is nil")
	}
	if len(fields) == 0 {
		return "", nil, nil
	}
	parts := make([]string, 0, len(fields))
	params := make(map[string]interface{}, len(fields))
	for _, field := range fields {
		value, err := getFieldValue(config, field)
		if err != nil {
			return "", nil, err
		}
		paramsValue, err := getFieldValueV2(config, field)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, field+"="+value)
		params[field] = paramsValue
	}
	return strings.Join(parts, ";"), params, nil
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

// getFieldValue получает значение поля структуры по имени (с учётом вложенных структур через точку)
// Использует yaml-теги для поиска полей (date_from -> DateFrom)
func getFieldValueV2(obj interface{}, fieldPath string) (interface{}, error) {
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

	return formatValueV2(val), nil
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
			return "null"
		}
		return formatValue(v.Elem())
	default:
		return fmt.Sprintf("%v", v)
	}
}

// formatValueV2 преобразует reflect.Value в строку
func formatValueV2(v reflect.Value) interface{} {
	switch v.Kind() {
	case reflect.String:
		intV, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return v.String()
		}
		return intV
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Bool:
		return v.Bool()
	case reflect.Ptr:
		if v.IsNil() {
			return nil
		}
		return formatValueV2(v.Elem())
	default:
		return fmt.Sprintf("%v", v)
	}
}

// FuturesUniversalClassicConfig хранит настройки для FuturesUniversalClassicTS
type FuturesUniversalClassicConfig struct {
	Version string `yaml:"version" json:"version"`
	// Список полей для генерации ключа идемпотентности
	IdempotencyKey        []string `yaml:"idempotencyKey" json:"idempotencyKey,omitempty"`
	EnableSavingDeals     bool     `yaml:"enable_saving_deals" json:"enable_saving_deals"`         // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution" json:"enable_saving_execution"` // Сохранять executions в БД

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
	LongThreshold        float64 `yaml:"long_threshold" json:"long_threshold" scenario:"name=long_threshold,type=float64"`                         // порог для входа в long
	ShortThreshold       float64 `yaml:"short_threshold" json:"short_threshold" scenario:"name=short_threshold,type=float64"`                      // порог для входа в short
	ThresholdAlivePeriod int     `yaml:"threshold_alive_period" json:"threshold_alive_period" scenario:"name=threshold_alive_period,type=float64"` // период жизни порога

	CloseBeforeWeekend bool `yaml:"close_before_weekend" json:"close_before_weekend" scenario:"name=close_before_weekend,type=bool"`
	// Досрочное закрытие перед неторговым днём: если на следующий календарный день торгов нет,
	// закрываем сделку в это время (минуты от 00:00, напр. 1350 = 22:30). 0 — фича выключена.
	CloseBeforeNonTradingDayTime int      `yaml:"close_before_non_trading_day_time" json:"close_before_non_trading_day_time" scenario:"name=close_before_non_trading_day_time,type=int"`
	TakeProfit                   *float64 `yaml:"take_profit" json:"take_profit,omitempty" scenario:"name=take_profit,type=float64"` //
	StopLoss                     *float64 `yaml:"stop_loss" json:"stop_loss,omitempty" scenario:"name=stop_loss,type=float64"`       //
}

func (c *FuturesUniversalClassicConfig) Clone() *FuturesUniversalClassicConfig {
	return &FuturesUniversalClassicConfig{
		Version:                      c.Version,
		IdempotencyKey:               c.IdempotencyKey,
		EnableSavingDeals:            c.EnableSavingDeals,
		EnableSavingExecution:        c.EnableSavingExecution,
		InstrumentType:               c.InstrumentType,
		StartCapital:                 c.StartCapital,
		RiskFreeRate:                 c.RiskFreeRate,
		AbsoluteCommission:           c.AbsoluteCommission,
		AllocationPerPosition:        c.AllocationPerPosition,
		DateFrom:                     c.DateFrom,
		DateTo:                       c.DateTo,
		StartWindowTime:              c.StartWindowTime,
		EndWindowTime:                c.EndWindowTime,
		OpenDealTime:                 c.OpenDealTime,
		CloseDealTime:                c.CloseDealTime,
		LongThreshold:                c.LongThreshold,
		ShortThreshold:               c.ShortThreshold,
		CloseBeforeWeekend:           c.CloseBeforeWeekend,
		CloseBeforeNonTradingDayTime: c.CloseBeforeNonTradingDayTime,
		TakeProfit:                   c.TakeProfit,
		StopLoss:                     c.StopLoss,
	}
}

// Validate проверяет корректность FuturesUniversalClassicConfig
func (c *FuturesUniversalClassicConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("futures simple config is nil")
	}

	if c.InstrumentType == "" {
		return fmt.Errorf("instrument type should be set")
	}

	if c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be greater than 0")
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *FuturesUniversalClassicConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string

	params := make(map[string]interface{}, len(c.IdempotencyKey))
	for _, key := range c.IdempotencyKey {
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

// LoadFuturesUniversalClassicConfig загружает FuturesUniversalClassicConfig из файла
func LoadFuturesUniversalClassicConfig(path string) (*FuturesUniversalClassicConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config FuturesUniversalClassicConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// FuturesRTCConfig хранит настройки для FuturesRTC TS (копия FuturesUniversalClassicConfig)
type FuturesRTCConfig FuturesUniversalClassicConfig

// Validate проверяет корректность FuturesRTCConfig
func (c *FuturesRTCConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("futures rtc config is nil")
	}

	if c.InstrumentType == "" {
		return fmt.Errorf("instrument type should be set")
	}

	if c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be greater than 0")
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *FuturesRTCConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string

	for _, key := range c.IdempotencyKey {
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ";"), nil, nil
}

// FundIndexConfig хранит настройки для FundIndexOutsidersTS
type FundIndexConfig struct {
	Version string `yaml:"version"`
	// Список полей для генерации ключа идемпотентности
	IdempotencyKey        []string `yaml:"idempotencyKey"`
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`     // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution"` // Сохранять executions в БД

	// Общие настройки
	InstrumentType        string   `yaml:"instrument_type"`                                          // Тип инструмента
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"` // начальный капитал
	RiskFreeRate          *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`         // абсолютная комиссия за контракт
	AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"` // аллокация на позицию

	// Период
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // начальная дата
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // конечная дата
}

func (c *FundIndexConfig) Clone() *FundIndexConfig {
	return &FundIndexConfig{
		Version:               c.Version,
		IdempotencyKey:        c.IdempotencyKey,
		EnableSavingDeals:     c.EnableSavingDeals,
		EnableSavingExecution: c.EnableSavingExecution,
		InstrumentType:        c.InstrumentType,
		StartCapital:          c.StartCapital,
		RiskFreeRate:          c.RiskFreeRate,
		AbsoluteCommission:    c.AbsoluteCommission,
		AllocationPerPosition: c.AllocationPerPosition,
		DateFrom:              c.DateFrom,
		DateTo:                c.DateTo,
	}
}

// Validate проверяет корректность FundIndexConfig
func (c *FundIndexConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("fund index config is nil")
	}
	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *FundIndexConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string
	for _, key := range c.IdempotencyKey {
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ";"), nil, nil
}

// TrendCheckConfig хранит настройки для TrendCheckTS
type TrendCheckConfig struct {
	Version string `yaml:"version"`

	Label *string `yaml:"label" scenario:"name=label,type=string"`

	// Список полей для генерации ключа идемпотентности
	IdempotencyKey        []string `yaml:"idempotencyKey"`
	EnableSavingDeals     bool     `yaml:"enable_saving_deals"`     // Сохранять сделки в БД
	EnableSavingExecution bool     `yaml:"enable_saving_execution"` // Сохранять executions в БД

	// Общие настройки
	InstrumentType        string   `yaml:"instrument_type"`                                          // Тип инструмента
	StartCapital          *float64 `yaml:"start_capital" scenario:"name=start_capital,type=float64"` // начальный капитал
	RiskFreeRate          *float64 `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`
	AbsoluteCommission    *float64 `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`         // абсолютная комиссия за контракт
	AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"` // аллокация на позицию

	// Период
	DateFrom *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"` // начальная дата
	DateTo   *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`     // конечная дата

	// Периоды скользящих средних для MA Crossover стратегии
	ShortMAPeriod *int `yaml:"short_ma_period" scenario:"name=short_ma_period,type=int"` // период короткой скользящей средней
	LongMAPeriod  *int `yaml:"long_ma_period" scenario:"name=long_ma_period,type=int"`   // период длинной скользящей средней

	SkipOpeningOnMorningSession bool `yaml:"skip_opening_on_morning_session"  scenario:"name=skip_opening_on_morning_session,type=bool"` // Пропустить открытие на утренней сессию
	SkipClosingOnMorningSession bool `yaml:"skip_closing_on_morning_session"  scenario:"name=skip_closing_on_morning_session,type=bool"` // Пропустить закрытие на утренней сессию
	SkipOpeningOnEveningSession bool `yaml:"skip_opening_on_evening_session"  scenario:"name=skip_opening_on_evening_session,type=bool"` // Пропустить открытие на вечерней сессию
	SkipClosingOnEveningSession bool `yaml:"skip_closing_on_evening_session"  scenario:"name=skip_closing_on_evening_session,type=bool"` // Пропустить закрытие на вечерней сессию
}

func (c *TrendCheckConfig) Clone() *TrendCheckConfig {
	return &TrendCheckConfig{
		Version:               c.Version,
		IdempotencyKey:        c.IdempotencyKey,
		EnableSavingDeals:     c.EnableSavingDeals,
		EnableSavingExecution: c.EnableSavingExecution,
		InstrumentType:        c.InstrumentType,
		StartCapital:          c.StartCapital,
		RiskFreeRate:          c.RiskFreeRate,
		AbsoluteCommission:    c.AbsoluteCommission,
		AllocationPerPosition: c.AllocationPerPosition,
		DateFrom:              c.DateFrom,
		DateTo:                c.DateTo,
		ShortMAPeriod:         c.ShortMAPeriod,
		LongMAPeriod:          c.LongMAPeriod,
	}
}

// Validate проверяет корректность TrendCheckConfig
func (c *TrendCheckConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("trend check config is nil")
	}

	if c.ShortMAPeriod == nil || *c.ShortMAPeriod <= 0 {
		return fmt.Errorf("short_ma_period must be set and greater than 0")
	}

	if c.LongMAPeriod == nil || *c.LongMAPeriod <= 0 {
		return fmt.Errorf("long_ma_period must be set and greater than 0")
	}

	if *c.ShortMAPeriod >= *c.LongMAPeriod {
		return fmt.Errorf("short_ma_period (%d) must be less than long_ma_period (%d)",
			*c.ShortMAPeriod, *c.LongMAPeriod)
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *TrendCheckConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	params := make(map[string]interface{}, len(c.IdempotencyKey))
	var parts []string
	for _, key := range c.IdempotencyKey {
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

// SimpleTrendConfig хранит настройки для SimpleTrendTS (копия TrendCheckConfig)
type SimpleTrendConfig TrendCheckConfig

// Validate проверяет корректность SimpleTrendConfig
func (c *SimpleTrendConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("simple trend config is nil")
	}

	if c.ShortMAPeriod == nil || *c.ShortMAPeriod <= 0 {
		return fmt.Errorf("short_ma_period must be set and greater than 0")
	}

	if c.LongMAPeriod == nil || *c.LongMAPeriod <= 0 {
		return fmt.Errorf("long_ma_period must be set and greater than 0")
	}

	if *c.ShortMAPeriod >= *c.LongMAPeriod {
		return fmt.Errorf("short_ma_period (%d) must be less than long_ma_period (%d)",
			*c.ShortMAPeriod, *c.LongMAPeriod)
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *SimpleTrendConfig) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	var parts []string
	for _, key := range c.IdempotencyKey {
		value, err := getFieldValue(c, key)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ";"), nil, nil
}

// FilteredTrendV1Config хранит настройки для FilteredTrendV1TS (копия TrendCheckConfig)
type FilteredTrendV1Config TrendCheckConfig

// Validate проверяет корректность FilteredTrendV1Config
func (c *FilteredTrendV1Config) Validate() error {
	if c == nil {
		return fmt.Errorf("filtered trend v1 config is nil")
	}

	if c.ShortMAPeriod == nil || *c.ShortMAPeriod <= 0 {
		return fmt.Errorf("short_ma_period must be set and greater than 0")
	}

	if c.LongMAPeriod == nil || *c.LongMAPeriod <= 0 {
		return fmt.Errorf("long_ma_period must be set and greater than 0")
	}

	if *c.ShortMAPeriod >= *c.LongMAPeriod {
		return fmt.Errorf("short_ma_period (%d) must be less than long_ma_period (%d)",
			*c.ShortMAPeriod, *c.LongMAPeriod)
	}

	return nil
}

// GenerateKey генерирует ключ идемпотентности на основе списка полей из IdempotencyKey
func (c *FilteredTrendV1Config) GenerateKey() (string, map[string]interface{}, error) {
	if c == nil {
		return "", nil, fmt.Errorf("config is nil")
	}

	if len(c.IdempotencyKey) == 0 {
		return "", nil, nil
	}

	params := make(map[string]interface{}, len(c.IdempotencyKey))
	var parts []string
	for _, key := range c.IdempotencyKey {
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
