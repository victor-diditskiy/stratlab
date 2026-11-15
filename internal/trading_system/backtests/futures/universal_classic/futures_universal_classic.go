package universal_classic

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

const (
	// PriceSliceLen длина слайсов EntryPrices, ExitPrices
	PriceSliceLen                    = 30
	eveningClosingPriceIdx           = 90
	futuresUniversalClassicSMAPeriod = 5
)

type futuresUniversalClassicSMASampleCount struct {
	StartWindow int `json:"start_window"`
	EndWindow   int `json:"end_window"`
}

type futuresUniversalClassicSignal struct {
	SignalAt            time.Time
	StartWindowSMA      float64
	EndWindowSMA        float64
	Koef                float64
	StartWindowPriceIdx int
	CloseWindowPriceIdx int
	SMASampleCount      futuresUniversalClassicSMASampleCount
}

type futuresUniversalClassicDealMetadata struct {
	SignalAt        time.Time                             `json:"signal_at"`
	StartWindowSMA  float64                               `json:"start_window_sma"`
	EndWindowSMA    float64                               `json:"end_window_sma"`
	Koef            float64                               `json:"koef"`
	ShortThreshold  float64                               `json:"short_threshold"`
	LongThreshold   float64                               `json:"long_threshold"`
	SMAPeriod       int                                   `json:"sma_period"`
	SMASampleCount  futuresUniversalClassicSMASampleCount `json:"sma_sample_count"`
	StrategyVersion string                                `json:"strategy_version"`
}

type FuturesUniversalClassicPosition struct {
	Type                deals.DealType
	StartWindowPriceIdx int
	CloseWindowPriceIdx int
	EntryPriceIdx       int
	EntryPrices         []*store.PriceCandle
	ExitPriceIdx        int
	ExitPrices          []*store.PriceCandle
	Koef                float64
	Signal              futuresUniversalClassicSignal
}

func NewFuturesUniversalClassicPosition(koef float64, shortThreshold, longThreshold float64, startWindowPriceIdx, closeWindowPriceIdx int) *FuturesUniversalClassicPosition {
	var dealType deals.DealType
	if koef <= shortThreshold {
		dealType = deals.ShortType
	} else if koef >= longThreshold {
		dealType = deals.LongType
	}

	return &FuturesUniversalClassicPosition{
		Type:                dealType,
		Koef:                koef,
		StartWindowPriceIdx: startWindowPriceIdx,
		CloseWindowPriceIdx: closeWindowPriceIdx,
	}
}

func consumeFuturesUniversalClassicSignal(signal **futuresUniversalClassicSignal, shortThreshold, longThreshold float64) *FuturesUniversalClassicPosition {
	if signal == nil || *signal == nil {
		return nil
	}

	snapshot := **signal
	position := NewFuturesUniversalClassicPosition(snapshot.Koef, shortThreshold, longThreshold, snapshot.StartWindowPriceIdx, snapshot.CloseWindowPriceIdx)
	position.Signal = snapshot
	*signal = nil

	return position
}

func futuresUniversalClassicSMASampleSize(currentIdx int) int {
	return min(futuresUniversalClassicSMAPeriod, currentIdx)
}

func (s futuresUniversalClassicSignal) metadata(config trading_system.FuturesUniversalClassicConfig) (json.RawMessage, error) {
	metadata, err := json.Marshal(futuresUniversalClassicDealMetadata{
		SignalAt:        s.SignalAt,
		StartWindowSMA:  s.StartWindowSMA,
		EndWindowSMA:    s.EndWindowSMA,
		Koef:            s.Koef,
		ShortThreshold:  config.ShortThreshold,
		LongThreshold:   config.LongThreshold,
		SMAPeriod:       futuresUniversalClassicSMAPeriod,
		SMASampleCount:  s.SMASampleCount,
		StrategyVersion: config.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal futures simple deal metadata: %w", err)
	}

	return metadata, nil
}

func (f *FuturesUniversalClassicPosition) IsSkipped() bool {
	if f.Type == "" {
		return true
	}

	return false
}

func (f *FuturesUniversalClassicPosition) IsOpened() bool {
	return f.EntryPrices != nil
}

func (f *FuturesUniversalClassicPosition) IsClosed() bool {
	return f.ExitPrices != nil
}

func (f *FuturesUniversalClassicPosition) IsCompleted() bool {
	return f.EntryPrices != nil && f.ExitPrices != nil
}

// FuturesUniversalClassicTS реализует простую торговую систему для фьючерсов
type FuturesUniversalClassicTS struct {
	name            trading_system.TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	gluer           gluer.Gluer
	reportGenerator *report.ReportGenerator
	config          *trading_system.FuturesUniversalClassicConfig
	executions      *store.ExecutionStore
}

// NewFuturesUniversalClassicTS создаёт новый экземпляр FuturesUniversalClassicTS с конфигом из файла
func NewFuturesUniversalClassicTS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
	gluer gluer.Gluer,
	reportGenerator *report.ReportGenerator,
	executions *store.ExecutionStore,
) (*FuturesUniversalClassicTS, error) {
	config, err := trading_system.LoadFuturesUniversalClassicConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load futures simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid futures simple config: %w", err)
	}

	return &FuturesUniversalClassicTS{
		name:            trading_system.FuturesUniversalClassicSystemName,
		securityStore:   securityStore,
		dealFactory:     dealFactory,
		gluer:           gluer,
		reportGenerator: reportGenerator,
		config:          config,
		executions:      executions,
	}, nil
}

// Execute выполняет простую торговую систему для фьючерсов
func (fts *FuturesUniversalClassicTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	config := *fts.config
	key, _, err := config.GenerateKey()
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate key: %w", err)
	}

	// Извлекаем даты из конфига
	var from, to time.Time
	if config.DateFrom != nil {
		from = *config.DateFrom
	}

	if from.IsZero() {
		return nil, "", fmt.Errorf("date_from has not been set")
	}

	if config.DateTo != nil {
		to = *config.DateTo
	}

	if to.IsZero() {
		return nil, "", fmt.Errorf("date_to has not been set")
	}

	localDealFactory := fts.dealFactory.Clone()
	// Configure deal factory
	fts.configureDealFactory(localDealFactory, &config)

	securities, err := fts.securityStore.FindBy(ctx, store.SecurityFilter{
		InstrumentType:      config.InstrumentType,
		LastDayOfAppealFrom: &from,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to find securities: %w", err)
	}

	securityMap := make(map[string]*store.Security)
	for _, security := range securities {
		securityMap[security.TradeCode] = security
	}

	var gluedPrices []*store.PriceCandle
	// Используем кэш склеенных цен если доступен
	if fts.gluedPriceCache != nil {
		var err error
		gluedPrices, err = fts.gluedPriceCache.Get(ctx, config.InstrumentType, from, to)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get glued prices from cache: %w", err)
		}
	} else {
		return nil, "", fmt.Errorf("gluedPriceCache is not set - fallback removed")
	}

	return ExecutePrices(ctx, config, gluedPrices, securityMap, localDealFactory, key, false)
}

func (fts *FuturesUniversalClassicTS) Clone() trading_system.TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := fts.config.Clone()
	return &FuturesUniversalClassicTS{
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
func (fts *FuturesUniversalClassicTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FuturesUniversalClassicTS) ShouldSaveDeals() bool {
	return fts.config != nil && fts.config.EnableSavingDeals
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *FuturesUniversalClassicTS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *FuturesUniversalClassicTS) LoadConfig(path string) (interface{}, error) {
	return trading_system.LoadFuturesUniversalClassicConfig(path)
}

// Name возвращает название торговой системы
func (fts *FuturesUniversalClassicTS) Name() trading_system.TradingSystemName {
	return fts.name
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *FuturesUniversalClassicTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesUniversalClassicTS) ApplyConfig(config interface{}) error {
	futuresUniversalClassicConfig, ok := config.(*trading_system.FuturesUniversalClassicConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesUniversalClassicConfig, got %T", config)
	}
	fts.config = futuresUniversalClassicConfig
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *FuturesUniversalClassicTS) configureDealFactory(dealFactory deals.DealFactory, config *trading_system.FuturesUniversalClassicConfig) {
	dealFactory.Reset()

	if config.AbsoluteCommission != 0 {
		dealFactory.WithAbsoluteCommission(config.AbsoluteCommission)
	}
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *FuturesUniversalClassicTS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
// Использует securityStore для получения списка фьючерсов
func (fts *FuturesUniversalClassicTS) GetTickersForCache(ctx context.Context) ([]string, error) {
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
