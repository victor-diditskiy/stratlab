package index_outsiders

import (
	"context"
	"fmt"
	"os"

	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"gopkg.in/yaml.v3"
)

var (
	outsiders = map[string]struct{}{
		"SMLT":  {},
		"DELI":  {},
		"GTRK":  {},
		"WUSH":  {},
		"DZRD":  {},
		"DIAS":  {},
		"SGZH":  {},
		"ROLO":  {},
		"MTLRP": {},
	}
)

// FundIndexOutsidersTS реализует торговую систему на основе индексных/фондовых данных.
// Бизнес-логика Execute() будет добавлена позже.
type FundIndexOutsidersTS struct {
	name          trading_system.TradingSystemName
	securityStore store.SecuritiesStoreInterface
	priceStore    store.PriceCandleStore
	dealFactory   deals.DealFactory
	gluer         gluer.Gluer
	config        *trading_system.FundIndexConfig
	executions    *store.ExecutionStore
}

// NewFundIndexOutsidersTS создаёт новый экземпляр FundIndexOutsidersTS с конфигом из файла
func NewFundIndexOutsidersTS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
	priceStore store.PriceCandleStore,
	executions *store.ExecutionStore,
) (*FundIndexOutsidersTS, error) {
	config, err := loadFundIndexConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load fund index config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid fund index config: %w", err)
	}

	return &FundIndexOutsidersTS{
		name:          trading_system.FundIndexSystemName,
		securityStore: securityStore,
		dealFactory:   dealFactory,
		config:        config,
		priceStore:    priceStore,
		executions:    executions,
	}, nil
}

// Clone возвращает копию FundIndexOutsidersTS
func (fts *FundIndexOutsidersTS) Clone() trading_system.TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := fts.config.Clone()
	return &FundIndexOutsidersTS{
		name:          fts.name,
		securityStore: fts.securityStore,
		dealFactory:   dealFactory,
		gluer:         fts.gluer,
		priceStore:    fts.priceStore,
		config:        config,
		executions:    fts.executions,
	}
}

// Name возвращает название торговой системы
func (fts *FundIndexOutsidersTS) Name() trading_system.TradingSystemName {
	return fts.name
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *FundIndexOutsidersTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FundIndexOutsidersTS) ShouldSaveDeals() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingDeals
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *FundIndexOutsidersTS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *FundIndexOutsidersTS) LoadConfig(path string) (interface{}, error) {
	return loadFundIndexConfig(path)
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FundIndexOutsidersTS) ApplyConfig(config interface{}) error {
	fundIndexConfig, ok := config.(*trading_system.FundIndexConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FundIndexConfig, got %T", config)
	}
	fts.config = fundIndexConfig
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *FundIndexOutsidersTS) configureDealFactory(dealFactory deals.DealFactory, config *trading_system.FundIndexConfig) {
	dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
}

// loadFundIndexConfig загружает FundIndexConfig из файла
func loadFundIndexConfig(path string) (*trading_system.FundIndexConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config trading_system.FundIndexConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *FundIndexOutsidersTS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
func (fts *FundIndexOutsidersTS) GetTickersForCache(ctx context.Context) ([]string, error) {
	config := fts.config
	if config == nil {
		return nil, fmt.Errorf("config is not set")
	}

	from := config.DateFrom
	if from == nil || from.IsZero() {
		return nil, fmt.Errorf("date_from is not set in config")
	}

	securities, err := fts.securityStore.FindBy(ctx, store.SecurityFilter{
		InstrumentType:      config.InstrumentType,
		LastDayOfAppealFrom: from,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find securities: %w", err)
	}

	tickers := make([]string, 0, len(securities))
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}

	return tickers, nil
}
