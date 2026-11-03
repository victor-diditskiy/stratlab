package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// FuturesSimpleTS — каркас фьючерсной ТС на основе FuturesUniversalClassic.
type FuturesSimpleTS struct {
	name            TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	gluer           gluer.Gluer
	reportGenerator *report.ReportGenerator
	config          *FuturesSimpleConfig
	executions      *store.ExecutionStore
}

// NewFuturesSimpleTS создаёт новый экземпляр FuturesSimpleTS с конфигом из файла
func NewFuturesSimpleTS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
	gluer gluer.Gluer,
	reportGenerator *report.ReportGenerator,
	executions *store.ExecutionStore,
) (*FuturesSimpleTS, error) {
	config, err := LoadFuturesSimpleConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load futures simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid futures simple config: %w", err)
	}

	return &FuturesSimpleTS{
		name:            FuturesSimpleSystemName,
		securityStore:   securityStore,
		dealFactory:     dealFactory,
		gluer:           gluer,
		reportGenerator: reportGenerator,
		config:          config,
		executions:      executions,
	}, nil
}

// Execute пока не реализует торговую логику.
func (fts *FuturesSimpleTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	return nil, "", nil
}

func (fts *FuturesSimpleTS) Clone() TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := fts.config.Clone()
	return &FuturesSimpleTS{
		name:            fts.name,
		securityStore:   fts.securityStore,
		gluedPriceCache: fts.gluedPriceCache,
		dealFactory:     dealFactory,
		gluer:           fts.gluer,
		reportGenerator: fts.reportGenerator,
		config:          config,
		executions:      fts.executions,
	}
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *FuturesSimpleTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FuturesSimpleTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(fts.config)
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *FuturesSimpleTS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *FuturesSimpleTS) LoadConfig(path string) (interface{}, error) {
	return LoadFuturesSimpleConfig(path)
}

// Name возвращает название торговой системы
func (fts *FuturesSimpleTS) Name() TradingSystemName {
	return fts.name
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *FuturesSimpleTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesSimpleTS) ApplyConfig(config interface{}) error {
	futuresSimpleConfig, ok := config.(*FuturesSimpleConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesSimpleConfig, got %T", config)
	}
	fts.config = futuresSimpleConfig
	return nil
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *FuturesSimpleTS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
// Использует securityStore для получения списка фьючерсов
func (fts *FuturesSimpleTS) GetTickersForCache(ctx context.Context) ([]string, error) {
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
