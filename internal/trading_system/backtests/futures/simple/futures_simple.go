package simple

import (
	"context"
	"fmt"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// FuturesSimpleTS — offline-реверс по минутной скользящей и московскому расписанию.
type FuturesSimpleTS struct {
	name            trading_system.TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	gluer           gluer.Gluer
	reportGenerator *report.ReportGenerator
	config          *trading_system.FuturesSimpleConfig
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
	config, err := trading_system.LoadFuturesSimpleConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load futures simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid futures simple config: %w", err)
	}

	return &FuturesSimpleTS{
		name:            trading_system.FuturesSimpleSystemName,
		securityStore:   securityStore,
		dealFactory:     dealFactory,
		gluer:           gluer,
		reportGenerator: reportGenerator,
		config:          config,
		executions:      executions,
	}, nil
}

func (fts *FuturesSimpleTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	cfg := fts.config.Normalized()
	if err := cfg.Validate(); err != nil {
		return nil, "", err
	}
	key, _, err := cfg.GenerateKey()
	if err != nil {
		return nil, "", err
	}
	if fts.gluedPriceCache == nil || fts.securityStore == nil || fts.dealFactory == nil {
		return nil, "", fmt.Errorf("FuturesSimple requires cache, securities and deal factory")
	}
	logic, err := newFuturesSimpleLogic(cfg.LogicVariant, cfg.LogicRevision)
	if err != nil {
		return nil, "", err
	}
	pool := fts.gluedPriceCache.ForFuturesSimple(logic.calendar(), *cfg.DateFrom, *cfg.DateTo)
	prices, err := pool.Get(ctx, cfg.InstrumentType, *cfg.DateFrom, *cfg.DateTo)
	if err != nil {
		return nil, "", err
	}
	securities, err := fts.securityStore.FindBy(ctx, store.SecurityFilter{InstrumentType: cfg.InstrumentType})
	if err != nil {
		return nil, "", err
	}
	byTicker := make(map[string]*store.Security)
	for _, s := range securities {
		if err := (gluer.CalendarRollover{}).ValidateGroups([]gluer.PriceGroup{{Security: s}}); err != nil {
			return nil, "", err
		}
		if byTicker[s.TradeCode] != nil {
			return nil, "", fmt.Errorf("duplicate security %s", s.TradeCode)
		}
		byTicker[s.TradeCode] = s
	}
	filtered := make([]*store.PriceCandle, 0, len(prices))
	var previous time.Time
	for _, p := range prices {
		if p == nil {
			return nil, "", fmt.Errorf("nil FuturesSimple candle")
		}
		if p.Datetime.Before(*cfg.DateFrom) || !p.Datetime.Before(*cfg.DateTo) {
			continue
		}
		minute := p.Datetime.Truncate(time.Minute)
		if !previous.IsZero() && !minute.After(previous) {
			return nil, "", fmt.Errorf("unordered/duplicate FuturesSimple minute")
		}
		s := byTicker[p.Ticker]
		if err := (gluer.CalendarRollover{}).ValidateGroups([]gluer.PriceGroup{{Security: s, Prices: []store.PriceCandle{*p}}}); err != nil {
			return nil, "", err
		}
		filtered = append(filtered, p)
		previous = minute
	}
	return logic.execute(ctx, cfg, filtered, byTicker, key, fts.dealFactory)
}

func (fts *FuturesSimpleTS) Clone() trading_system.TradingSystem {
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
	return fts.config != nil && fts.config.EnableSavingDeals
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
	return trading_system.LoadFuturesSimpleConfig(path)
}

// Name возвращает название торговой системы
func (fts *FuturesSimpleTS) Name() trading_system.TradingSystemName {
	return fts.name
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *FuturesSimpleTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	if gluedPriceCache == nil {
		fts.gluedPriceCache = nil
		return
	}
	fts.gluedPriceCache = gluedPriceCache
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesSimpleTS) ApplyConfig(config interface{}) error {
	futuresSimpleConfig, ok := config.(*trading_system.FuturesSimpleConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesSimpleConfig, got %T", config)
	}
	if err := futuresSimpleConfig.Validate(); err != nil {
		return err
	}
	fts.config = futuresSimpleConfig.Normalized()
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
