package trading_system

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"math"
	"time"
)

// FuturesSimpleTS — offline-реверс по минутной скользящей и московскому расписанию.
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

func (fts *FuturesSimpleTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	cfg := fts.config.Clone()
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
	prices, err := fts.gluedPriceCache.Get(ctx, cfg.InstrumentType, *cfg.DateFrom, *cfg.DateTo)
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
	return fts.executeMinutes(ctx, cfg, filtered, byTicker, key)
}

type simplePosition struct {
	index     int
	size      int64
	direction deals.DealType
	metadata  json.RawMessage
}

func (fts *FuturesSimpleTS) executeMinutes(ctx context.Context, cfg *FuturesSimpleConfig, prices []*store.PriceCandle, securities map[string]*store.Security, key string) ([]*store.Deal, string, error) {
	average, err := indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
	if err != nil {
		return nil, "", err
	}
	msk := time.FixedZone("MSK", 3*60*60)
	capital := cfg.StartCapital
	var position *simplePosition
	var result []*store.Deal
	lastOpen, lastClose := "", ""
	factory := fts.dealFactory.Clone()
	closePosition := func(index int) error {
		if position == nil {
			return nil
		}
		entry, exit := prices[position.index], prices[index]
		deal, err := factory.Reset().WithAbsoluteCommission(cfg.AbsoluteCommission).
			WithInPrice([]*store.PriceCandle{entry}).WithOutPrice([]*store.PriceCandle{exit}).
			WithPositionPrices(prices[position.index+1:index+1]).WithBars(index-position.index).
			WithSize(position.size).WithSecurity(securities[entry.Ticker]).WithMetadata(position.metadata).
			MakeDeal(entry.Ticker, position.direction)
		if err != nil {
			return err
		}
		if deal == nil || math.IsNaN(deal.Profit) || math.IsInf(deal.Profit, 0) {
			return fmt.Errorf("invalid deal factory result")
		}
		capital += deal.Profit
		if math.IsNaN(capital) || math.IsInf(capital, 0) {
			return fmt.Errorf("capital overflow")
		}
		result = append(result, deal)
		position = nil
		return nil
	}
	for i, p := range prices {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		if i == 0 || prices[i-1].Ticker != p.Ticker {
			average, err = indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
			if err != nil {
				return nil, "", err
			}
		}
		value, ready := average.Value()
		local := p.Datetime.In(msk)
		date, minute := local.Format("2006-01-02"), local.Hour()*60+local.Minute()
		terminal := i == len(prices)-1 || prices[i+1].Ticker != p.Ticker
		if terminal {
			if err := closePosition(i); err != nil {
				return nil, "", err
			}
		} else {
			var direction deals.DealType
			if ready && p.Close > value {
				direction = deals.LongType
			}
			if ready && p.Close < value {
				direction = deals.ShortType
			}
			openDue := minute == cfg.OpenDealTime && lastOpen != date
			closeDue := minute == cfg.CloseDealTime && lastClose != date
			if closeDue {
				lastClose = date
				if cfg.OpenDealTime != cfg.CloseDealTime || (ready && direction != "" && position != nil && direction != position.direction) {
					if err := closePosition(i); err != nil {
						return nil, "", err
					}
				}
			}
			if openDue {
				lastOpen = date
				if ready && direction != "" && position == nil {
					quantity := math.Floor(capital * cfg.AllocationPerPosition / (p.Close / *securities[p.Ticker].PriceStep))
					if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity >= float64(math.MaxInt64) {
						return nil, "", fmt.Errorf("position size overflow")
					}
					if quantity >= 1 {
						metadata, err := json.Marshal(map[string]any{"moving_average_type": cfg.MovingAverageType, "moving_average_period": cfg.MovingAveragePeriod, "moving_average_value": value})
						if err != nil {
							return nil, "", err
						}
						position = &simplePosition{index: i, size: int64(quantity), direction: direction, metadata: metadata}
					}
				}
			}
		}
		if err := average.Add(p.Close); err != nil {
			return nil, "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return result, key, nil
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
	if gluedPriceCache == nil {
		fts.gluedPriceCache = nil
		return
	}
	fts.gluedPriceCache = gluedPriceCache.ForCalendarRollover()
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesSimpleTS) ApplyConfig(config interface{}) error {
	futuresSimpleConfig, ok := config.(*FuturesSimpleConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesSimpleConfig, got %T", config)
	}
	if err := futuresSimpleConfig.Validate(); err != nil {
		return err
	}
	fts.config = futuresSimpleConfig.Clone()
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
