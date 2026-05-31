package trading_system

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"
)

// Доступные названия торговых систем
const (
	SimpleTradingSystemName  TradingSystemName = "simple"
	FuturesSimpleSystemName  TradingSystemName = "FuturesSimple"
	MomentumSystem           TradingSystemName = "Momentum"
	MomentumV2System         TradingSystemName = "MomentumV2"
	DivFarmingSystemName     TradingSystemName = "DivFarming"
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

// TradingSystem определяет интерфейс для торговых стратегий
type TradingSystem interface {
	// Execute выполняет торговую систему и возвращает сделки
	Execute(ctx context.Context, tickers []string, from, to time.Time) ([]*deals.Deal, error)
	// Name возвращает название торговой системы
	Name() TradingSystemName
	// ApplyConfig применяет конфиг к существующей ТС
	ApplyConfig(config interface{}) error
	// GetConfig возвращает текущий конфиг ТС
	GetConfig() interface{}
	// LoadConfig загружает конфиг из файла и возвращает его
	LoadConfig(path string) (interface{}, error)
}
