package trading

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// TradingSystemsConfig is the root config structure
type TradingSystemsConfig struct {
	TradingSystems map[string]TradingSystemConfig `yaml:"trading_systems"`
}

// TradingSystemConfig describes a single trading system configuration
type TradingSystemConfig struct {
	ConfigFile string `yaml:"config_file"`
	Type       string `yaml:"type"`
}

// LoadTradingSystemsConfig loads the main trading systems configuration
func LoadTradingSystemsConfig(path string) (*TradingSystemsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config TradingSystemsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// LoadMomentumConfig loads MomentumConfig from file
func LoadMomentumConfig(path string) (*trading_system.MomentumConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read momentum config: %w", err)
	}

	var config trading_system.MomentumConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse momentum config: %w", err)
	}

	return &config, nil
}

// LoadSimpleConfig loads SimpleConfig from file
func LoadSimpleConfig(path string) (*trading_system.SimpleConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read simple config: %w", err)
	}

	var config trading_system.SimpleConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse simple config: %w", err)
	}

	return &config, nil
}

// LoadDivFarmingConfig loads DivFarmingConfig from file
func LoadDivFarmingConfig(path string) (*trading_system.DivFarmingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read div farming config: %w", err)
	}

	var config trading_system.DivFarmingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse div farming config: %w", err)
	}

	return &config, nil
}

// LoadFuturesUniversalClassicConfig loads FuturesUniversalClassicConfig from file
func LoadFuturesUniversalClassicConfig(path string) (*trading_system.FuturesUniversalClassicConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read futures simple config: %w", err)
	}

	var config trading_system.FuturesUniversalClassicConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse futures simple config: %w", err)
	}

	return &config, nil
}

// LoadDivFarmingLongConfig loads DivFarmingLongConfig from file for DivFarmingLong
func LoadDivFarmingLongConfig(path string) (*trading_system.DivFarmingLongConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read div farming long config: %w", err)
	}

	var config trading_system.DivFarmingLongConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse div farming long config: %w", err)
	}

	return &config, nil
}

// LoadDivFarmingMomentumConfig loads DivFarmingMomentumConfig from file for DivFarmingMomentum
func LoadDivFarmingMomentumConfig(path string) (*trading_system.DivFarmingMomentumConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read div farming momentum config: %w", err)
	}

	var config trading_system.DivFarmingMomentumConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse div farming momentum config: %w", err)
	}

	return &config, nil
}

// LoadFuturesRTCConfig loads FuturesRTCConfig from file
func LoadFuturesRTCConfig(path string) (*trading_system.FuturesRTCConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read futures rtc config: %w", err)
	}

	var config trading_system.FuturesRTCConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse futures rtc config: %w", err)
	}

	return &config, nil
}

// LoadTrendCheckConfig loads TrendCheckConfig from file
func LoadTrendCheckConfig(path string) (*trading_system.TrendCheckConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read trend check config: %w", err)
	}

	var config trading_system.TrendCheckConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse trend check config: %w", err)
	}

	return &config, nil
}

// LoadSimpleTrendConfig loads SimpleTrendConfig from file
func LoadSimpleTrendConfig(path string) (*trading_system.SimpleTrendConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read simple trend config: %w", err)
	}

	var config trading_system.SimpleTrendConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse simple trend config: %w", err)
	}

	return &config, nil
}

// LoadFilteredTrendV1Config loads FilteredTrendV1Config from file
func LoadFilteredTrendV1Config(path string) (*trading_system.FilteredTrendV1Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read filtered trend v1 config: %w", err)
	}

	var config trading_system.FilteredTrendV1Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse filtered trend v1 config: %w", err)
	}

	return &config, nil
}

// LoadFundIndexConfig loads FundIndexConfig from file
func LoadFundIndexConfig(path string) (*trading_system.FundIndexConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read fund index config: %w", err)
	}

	var config trading_system.FundIndexConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse fund index config: %w", err)
	}

	return &config, nil
}

// LoadFuturesSimpleConfig загружает конфиг FuturesSimple.
func LoadFuturesSimpleConfig(path string) (*trading_system.FuturesSimpleConfig, error) {
	return trading_system.LoadFuturesSimpleConfig(path)
}
