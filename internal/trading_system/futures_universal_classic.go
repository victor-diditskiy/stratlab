package trading_system

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"time"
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

func (s futuresUniversalClassicSignal) metadata(config FuturesUniversalClassicConfig) (json.RawMessage, error) {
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
	name            TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	gluer           gluer.Gluer
	reportGenerator *report.ReportGenerator
	config          *FuturesUniversalClassicConfig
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
	config, err := LoadFuturesUniversalClassicConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load futures simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid futures simple config: %w", err)
	}

	return &FuturesUniversalClassicTS{
		name:            FuturesUniversalClassicSystemName,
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

	dealsList := make([]*deals.Deal, 0)
	// map[price.Datetime.Format(RFC3339)]*store.PriceCandle*
	// var priceMap map[string]*store.PriceCandle
	// TODO creating map

	var startWindowSMA, endWindowSMA *float64
	var startWindowSMASampleCount int
	var startWindowPriceIdx, closeWindowPriceIdx int
	var pendingSignal *futuresUniversalClassicSignal

	capital := config.StartCapital
	var position *FuturesUniversalClassicPosition
	var maxMFE, maxMAE float64
	var maxMFEDate, maxMAEDate time.Time
	for i, price := range gluedPrices {
		// Время истории смещено на 1 мениту в будущее, поэтому время свечи в реале 13:31 это 13:32 в истории
		//timeInMinutes := fts.getPriceTime(price) - 1
		timeInMinutes := fts.getPriceTime(price)

		if timeInMinutes == config.StartWindowTime {
			startWindowSMA = indicators.CalculateSMA(gluedPrices, i, futuresUniversalClassicSMAPeriod)
			startWindowSMASampleCount = futuresUniversalClassicSMASampleSize(i)
			startWindowPriceIdx = i
		}

		if timeInMinutes == config.EndWindowTime {
			endWindowSMA = indicators.CalculateSMA(gluedPrices, i, futuresUniversalClassicSMAPeriod)
			closeWindowPriceIdx = i

			if startWindowSMA != nil && endWindowSMA != nil && *startWindowSMA > 0 {
				koef := (*endWindowSMA - *startWindowSMA) / *startWindowSMA
				pendingSignal = &futuresUniversalClassicSignal{
					SignalAt:            price.Datetime,
					StartWindowSMA:      *startWindowSMA,
					EndWindowSMA:        *endWindowSMA,
					Koef:                koef,
					StartWindowPriceIdx: startWindowPriceIdx,
					CloseWindowPriceIdx: closeWindowPriceIdx,
					SMASampleCount: futuresUniversalClassicSMASampleCount{
						StartWindow: startWindowSMASampleCount,
						EndWindow:   futuresUniversalClassicSMASampleSize(i),
					},
				}
				startWindowSMA, endWindowSMA = nil, nil
			}
		}

		if pendingSignal != nil && timeInMinutes == config.OpenDealTime {
			// Берём 30 свечей вперёд от текущей позиции
			endIdx := i + PriceSliceLen
			if endIdx > len(gluedPrices) {
				endIdx = len(gluedPrices)
			}

			// TODO: подумать над удалением startWindowPriceIdx и closeWindowPriceIdx
			position = consumeFuturesUniversalClassicSignal(&pendingSignal, config.ShortThreshold, config.LongThreshold)
			position.EntryPriceIdx = i
			position.EntryPrices = gluedPrices[i:endIdx]

			// Initialize MFE/MAE tracking
			maxMFE = 0
			maxMAE = 0

		}

		if position != nil {
			if position.IsSkipped() {
				//println(fmt.Sprintf("%s, koef %.5f, short tr %.4f, long tr %.4f, skip deal",
				//	gluedPrices[i].Datetime.Format(time.DateOnly), position.Koef, config.ShortThreshold, config.LongThreshold))

				position = nil
				continue
			}

			// Calculate MFE/MAE while position is open
			if position.IsOpened() && !position.IsCompleted() {
				switch position.Type {
				case deals.LongType:
					// MFE: max price increase from entry
					mfe := price.High - position.EntryPrices[0].Close
					if mfe > maxMFE {
						maxMFE = mfe
					}
					// MAE: max price decrease from entry
					mae := position.EntryPrices[0].Close - price.Low
					if mae > maxMAE {
						maxMAE = mae
					}
				case deals.ShortType:
					// MFE: max price decrease from entry (profit)
					mfe := position.EntryPrices[0].Close - price.Low
					if mfe > maxMFE {
						maxMFE = mfe
						maxMFEDate = price.Datetime
					}
					// MAE: max price increase from entry (loss)
					mae := position.EntryPrices[0].Close - price.High
					if mae < maxMAE {
						maxMAE = mae
						maxMAEDate = price.Datetime
					}
				}
			}

			{
				var rawProfit float64
				switch position.Type {
				case deals.ShortType:
					rawProfit = (position.EntryPrices[0].Close - price.Close) / position.EntryPrices[0].Close
				case deals.LongType:
					rawProfit = (price.Close - position.EntryPrices[0].Close) / position.EntryPrices[0].Close
				}

				if config.TakeProfit != nil {
					if rawProfit >= *config.TakeProfit {
						endIdx := i + PriceSliceLen
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s take profit procs %.2f", position.EntryPrices[0].Datetime.Format(time.DateOnly), rawProfit))
					}
				}

				if config.StopLoss != nil {
					if rawProfit <= *config.StopLoss {
						endIdx := i + PriceSliceLen
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s stop loss procs %.2f", position.EntryPrices[0].Datetime.Format(time.DateOnly), rawProfit))
					}
				}
			}

			if !position.IsCompleted() && config.CloseBeforeWeekend {
				if i+eveningClosingPriceIdx >= len(gluedPrices)-1 {
					continue
				}

				tomorrowDate := price.Datetime.Add(24 * time.Hour).Format(time.DateOnly)
				lastDayPrice := gluedPrices[i+eveningClosingPriceIdx-1]
				tomorrowPrice := gluedPrices[i+eveningClosingPriceIdx]
				// Ищем последнюю цену дня и первую цену следующего дня
				if price.Date == lastDayPrice.Date && price.Date != tomorrowPrice.Date {
					// Если цена след дня не выпадает на следующий день текущей цены по календарю
					if tomorrowPrice.Date != tomorrowDate {
						endIdx := i + PriceSliceLen
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s set closing before weekend", position.EntryPrices[0].Datetime.Format(time.DateOnly)))
					}
				}
			}

			if !position.IsCompleted() && timeInMinutes == config.CloseDealTime {
				// Берём 30 свечей вперёд от текущей позиции
				endIdx := i + PriceSliceLen
				if endIdx > len(gluedPrices) {
					endIdx = len(gluedPrices)
				}
				position.ExitPriceIdx = i
				position.ExitPrices = gluedPrices[i:endIdx]
			}

			if position.IsCompleted() {
				if position.EntryPrices[0].Ticker != position.ExitPrices[0].Ticker {
					// Если тикеры цены входа и цены выхода не равны, значит произошла смена контракта и сделку открывать нельзя
					position = nil

					continue
				}

				ticker := position.EntryPrices[0].Ticker

				capitalPerPosition := capital * config.AllocationPerPosition

				security := securityMap[price.Ticker]

				if security.PriceStep == nil {
					return nil, "", errors.Wrap(err, "price step should be set")
				}
				priceStep := *security.PriceStep

				if capitalPerPosition < (position.EntryPrices[0].Close / priceStep) {
					// Капитал меньше цены 1 фьюча
					break
				}
				size := int64(capitalPerPosition / (position.EntryPrices[0].Close / priceStep))
				var history []*store.PriceCandle
				if len(gluedPrices) < position.EntryPriceIdx+position.ExitPriceIdx {
					history = gluedPrices[position.EntryPriceIdx:]
				} else {
					history = gluedPrices[position.EntryPriceIdx:(position.EntryPriceIdx + position.ExitPriceIdx)]
				}

				// make deal
				// Создаем сделку
				// Convert MFE/MAE to total (for all contracts)
				metadata, err := position.Signal.metadata(config)
				if err != nil {
					return nil, "", err
				}

				deal, err := localDealFactory.
					WithInPrice(position.EntryPrices).
					WithOutPrice(position.ExitPrices).
					WithSize(size).
					WithPositionPrices(history).
					WithMAEMFE(maxMFE, maxMFEDate, maxMAE, maxMAEDate).
					WithSecurity(security).
					WithMetadata(metadata).
					MakeDeal(ticker, position.Type)

				if err != nil {
					return nil, "", fmt.Errorf("failed to make deal: %w", err)
				}

				capital += deal.Profit

				dealsList = append(dealsList, deal)

				position = nil
			}
		}
	}

	return dealsList, key, nil
}

func (fts *FuturesUniversalClassicTS) Clone() TradingSystem {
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

func (fts *FuturesUniversalClassicTS) getPriceTime(price *store.PriceCandle) int {
	priceHour := price.Datetime.Hour()
	priceMin := price.Datetime.Minute()
	timeInMinutes := priceHour*60 + priceMin
	return timeInMinutes
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *FuturesUniversalClassicTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FuturesUniversalClassicTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(fts.config)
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
	return LoadFuturesUniversalClassicConfig(path)
}

// Name возвращает название торговой системы
func (fts *FuturesUniversalClassicTS) Name() TradingSystemName {
	return fts.name
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *FuturesUniversalClassicTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesUniversalClassicTS) ApplyConfig(config interface{}) error {
	futuresUniversalClassicConfig, ok := config.(*FuturesUniversalClassicConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesUniversalClassicConfig, got %T", config)
	}
	fts.config = futuresUniversalClassicConfig
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *FuturesUniversalClassicTS) configureDealFactory(dealFactory deals.DealFactory, config *FuturesUniversalClassicConfig) {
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
