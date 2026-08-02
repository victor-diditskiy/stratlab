package trading_system

import (
	"context"
	"fmt"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type AntiMomentumConfig struct {
	DateFrom *time.Time `yaml:"date_from"`
	DateTo   *time.Time `yaml:"date_to"`
}

type AntiMomentum struct {
	name   TradingSystemName
	config *AntiMomentumConfig
}

// Name возвращает название торговой системы
func (mts *AntiMomentum) Name() TradingSystemName {
	return mts.name
}

// Execute реализует интерфейс TradingSystem
func (mts *AntiMomentum) Execute(ctx context.Context) ([]*store.Deal, error) {
	return nil, nil
}

// ApplyConfig применяет конфиг
func (mts *AntiMomentum) ApplyConfig(config interface{}) error {
	antiConfig, ok := config.(*AntiMomentumConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *AntiMomentumConfig, got %T", config)
	}
	mts.config = antiConfig
	return nil
}

// GetConfig возвращает текущую торговую конфигурацию
func (mts *AntiMomentum) GetConfig() interface{} {
	return mts.config
}

// LoadConfig загружает конфиг из файла
func (mts *AntiMomentum) LoadConfig(path string) (interface{}, error) {
	return nil, nil
}

// ShouldSaveDeals возвращает false
func (mts *AntiMomentum) ShouldSaveDeals() bool {
	return false
}

// ShouldSaveExecution возвращает false
func (mts *AntiMomentum) ShouldSaveExecution() bool {
	return false
}
