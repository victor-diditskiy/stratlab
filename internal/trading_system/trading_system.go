package trading_system

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Доступные названия торговых систем
const (
	FuturesSimpleSystemName           TradingSystemName = "FuturesSimple"
	SimpleTradingSystemName           TradingSystemName = "simple"
	FuturesUniversalClassicSystemName TradingSystemName = "FuturesUniversalClassic"
	FuturesRTCSystemName              TradingSystemName = "FuturesRTC"
	MomentumSystem                    TradingSystemName = "Momentum"
	MomentumV2System                  TradingSystemName = "MomentumV2"
	DivFarmingSystemName              TradingSystemName = "DivFarming"
	DivFarmingLongSystemName          TradingSystemName = "DivFarmingLong"
	DivFarmingMomentumSystemName      TradingSystemName = "DivFarmingMomentum"
	FundIndexSystemName               TradingSystemName = "FundIndex"
	TrendCheckSystemName              TradingSystemName = "TrendCheck"
	SimpleTrendSystemName             TradingSystemName = "SimpleTrend"
	FilteredTrendV1SystemName         TradingSystemName = "FilteredTrendV1"
	MultiStrategySystemName           TradingSystemName = "MultiStrategy"
)

// TradingSystemName - тип для идентификаторов торговых систем
type TradingSystemName string

// MomentumRatioType определяет тип отношения моментума для использования
type MomentumRatioType string

const ()

const (
	Ratio5_50   MomentumRatioType = "5/50"
	Ratio10_100 MomentumRatioType = "10/100"
	Ratio20_200 MomentumRatioType = "20/200"
)

// PriceCacheProvider определяет тикеры для прогрева кэша цен
type PriceCacheProvider interface {
	// GetTickersForCache возвращает тикеры необходимые ТС для работы
	// Период from/to каждая ТС берёт из своего конфига (config.DateFrom, config.DateTo)
	GetTickersForCache(ctx context.Context) ([]string, error)
}

// GluedPriceCacheProvider определяет тип инструмента для прогрева кэша склеенных цен
type GluedPriceCacheProvider interface {
	// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
	GetInstrumentType() string
}

// TradingSystem определяет интерфейс для торговых стратегий
type TradingSystem interface {
	// Execute выполняет торговую систему и возвращает сделки
	// Даты from/to берутся из конфига ТС
	Execute(ctx context.Context) ([]*store.Deal, string, error)
	// Name возвращает название торговой системы
	Name() TradingSystemName
	// ApplyConfig применяет конфиг к существующей ТС
	ApplyConfig(config interface{}) error
	// GetConfig возвращает текущий конфиг ТС
	GetConfig() interface{}
	// LoadConfig загружает конфиг из файла и возвращает его
	LoadConfig(path string) (interface{}, error)
	// ShouldSaveDeals возвращает true, если нужно сохранять сделки в БД
	ShouldSaveDeals() bool
	// ShouldSaveExecution возвращает true, если нужно сохранять execution в БД
	ShouldSaveExecution() bool
	// Clone Клонируй ТС для конкурентного выполнения
	Clone() TradingSystem
}
