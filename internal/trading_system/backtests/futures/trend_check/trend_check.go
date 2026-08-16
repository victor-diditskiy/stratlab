package trend_check

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"gopkg.in/yaml.v3"
)

const (
	// PriceSliceLen длина слайсов EntryPrices, ExitPrices
	PriceSliceLen = 30
)

// TrendCheckPosition представляет позицию для TrendCheckTS
type TrendCheckPosition struct {
	Type          deals.DealType
	EntryPriceIdx int
	EntryPrices   []*store.PriceCandle
	ExitPriceIdx  int
	ExitPrices    []*store.PriceCandle
}

func (p *TrendCheckPosition) IsOpened() bool {
	return p.EntryPrices != nil
}

func (p *TrendCheckPosition) IsCompleted() bool {
	return p.EntryPrices != nil && p.ExitPrices != nil
}

// TrendCheckTS реализует торговую систему для проверки трендов на фьючерсах.
// Стратегия: пересечение скользящих средних (MA Crossover).
// Короткая MA пересекает длинную MA снизу вверх → открыть LONG (закрыть SHORT)
// Короткая MA пересекает длинную MA сверху вниз → открыть SHORT (закрыть LONG)
type TrendCheckTS struct {
	name            trading_system.TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	config          *trading_system.TrendCheckConfig
}

// NewTrendCheckTS создаёт новый экземпляр TrendCheckTS с конфигом из файла
func NewTrendCheckTS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
) (*TrendCheckTS, error) {
	config, err := loadTrendCheckConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load trend check config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid trend check config: %w", err)
	}

	return &TrendCheckTS{
		name:          trading_system.TrendCheckSystemName,
		securityStore: securityStore,
		dealFactory:   dealFactory,
		config:        config,
	}, nil
}

// Execute выполняет торговую систему на основе пересечения скользящих средних.
// При каждом пересечении shortMA и longMA закрывает текущую позицию (если есть)
// и открывает новую в направлении нового тренда.
func (fts *TrendCheckTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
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
		return nil, "", fmt.Errorf("gluedPriceCache is not set")
	}

	shortPeriod := *config.ShortMAPeriod
	longPeriod := *config.LongMAPeriod

	dealsList := make([]*deals.Deal, 0)
	capital := *config.StartCapital
	var position *TrendCheckPosition
	var prevBullish *bool
	var maxMFE, maxMAE float64
	var maxMFEDate, maxMAEDate time.Time

	for i, price := range gluedPrices {
		// Нужно достаточно данных для расчёта длинной MA
		if i < longPeriod {
			continue
		}

		shortMA := calculateSMA(gluedPrices, i, shortPeriod)
		longMA := calculateSMA(gluedPrices, i, longPeriod)
		if shortMA == nil || longMA == nil {
			continue
		}

		isBullish := *shortMA > *longMA

		if prevBullish == nil {
			// Первый раз — просто запоминаем направление, не открываем позицию
			prevBullish = lo.ToPtr(isBullish)
			continue
		}

		if *prevBullish != isBullish {
			// Обнаружено пересечение MA — закрываем текущую позицию (если есть)
			if position != nil && position.IsOpened() && !position.IsCompleted() {
				// Закрываем позицию по текущей цене
				endIdx := i + PriceSliceLen
				if endIdx > len(gluedPrices) {
					endIdx = len(gluedPrices)
				}
				position.ExitPriceIdx = i
				position.ExitPrices = gluedPrices[i:endIdx]

				// Проверяем, что тикеры цены входа и выхода совпадают
				if position.EntryPrices[0].Ticker == position.ExitPrices[0].Ticker {
					ticker := position.EntryPrices[0].Ticker
					capitalPerPosition := capital * *config.AllocationPerPosition

					security := securityMap[gluedPrices[i].Ticker]
					if security == nil {
						position = nil
						prevBullish = lo.ToPtr(isBullish)
						continue
					}

					if security.PriceStep == nil {
						position = nil
						prevBullish = lo.ToPtr(isBullish)
						continue
					}
					priceStep := *security.PriceStep

					if capitalPerPosition < (position.EntryPrices[0].Close / priceStep) {
						// Капитал меньше цены 1 фьюча — пропускаем
						position = nil
						prevBullish = lo.ToPtr(isBullish)
						continue
					}
					size := int64(capitalPerPosition / (position.EntryPrices[0].Close / priceStep))

					// История цен между входом и выходом (для расчёта MFE/MAE)
					var history []*store.PriceCandle
					if position.ExitPriceIdx > position.EntryPriceIdx {
						history = gluedPrices[position.EntryPriceIdx:position.ExitPriceIdx]
					} else {
						history = gluedPrices[position.EntryPriceIdx:]
					}

					deal, err := localDealFactory.
						WithInPrice(position.EntryPrices).
						WithOutPrice(position.ExitPrices).
						WithSize(size).
						WithPositionPrices(history).
						WithMAEMFE(maxMFE, maxMFEDate, maxMAE, maxMAEDate).
						WithSecurity(security).
						MakeDeal(ticker, position.Type)

					if err != nil {
						return nil, "", fmt.Errorf("failed to make deal: %w", err)
					}

					capital += deal.Profit
					dealsList = append(dealsList, deal)
				}
			}

			// Открываем новую позицию в направлении нового тренда
			endIdx := i + PriceSliceLen
			if endIdx > len(gluedPrices) {
				endIdx = len(gluedPrices)
			}

			var dealType deals.DealType
			if isBullish {
				dealType = deals.LongType
			} else {
				dealType = deals.ShortType
			}

			position = &TrendCheckPosition{
				Type:          dealType,
				EntryPriceIdx: i,
				EntryPrices:   gluedPrices[i:endIdx],
			}
			maxMFE = 0
			maxMAE = 0
			maxMFEDate = time.Time{}
			maxMAEDate = time.Time{}

			prevBullish = lo.ToPtr(isBullish)
			continue
		}

		// Отслеживаем MFE/MAE пока позиция открыта
		if position != nil && position.IsOpened() && !position.IsCompleted() {
			switch position.Type {
			case deals.LongType:
				// MFE: максимальный рост цены от входа
				mfe := price.High - position.EntryPrices[0].Close
				if mfe > maxMFE {
					maxMFE = mfe
					maxMFEDate = price.Datetime
				}
				// MAE: максимальное падение цены от входа
				mae := position.EntryPrices[0].Close - price.Low
				if mae > maxMAE {
					maxMAE = mae
					maxMAEDate = price.Datetime
				}
			case deals.ShortType:
				// MFE: максимальное падение цены (прибыль для шорта)
				mfe := position.EntryPrices[0].Close - price.Low
				if mfe > maxMFE {
					maxMFE = mfe
					maxMFEDate = price.Datetime
				}
				// MAE: максимальный рост цены (убыток для шорта)
				mae := position.EntryPrices[0].Close - price.High
				if mae < maxMAE {
					maxMAE = mae
					maxMAEDate = price.Datetime
				}
			}
		}
	}

	return dealsList, key, nil
}

// Clone возвращает копию TrendCheckTS
func (fts *TrendCheckTS) Clone() trading_system.TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := fts.config.Clone()
	return &TrendCheckTS{
		name:            fts.name,
		securityStore:   fts.securityStore,
		gluedPriceCache: fts.gluedPriceCache,
		dealFactory:     dealFactory,
		config:          config,
	}
}

// Name возвращает название торговой системы
func (fts *TrendCheckTS) Name() trading_system.TradingSystemName {
	return fts.name
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *TrendCheckTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *TrendCheckTS) ShouldSaveDeals() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingDeals
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *TrendCheckTS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *TrendCheckTS) LoadConfig(path string) (interface{}, error) {
	return loadTrendCheckConfig(path)
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *TrendCheckTS) ApplyConfig(config interface{}) error {
	trendCheckConfig, ok := config.(*trading_system.TrendCheckConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *TrendCheckConfig, got %T", config)
	}
	fts.config = trendCheckConfig
	return nil
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *TrendCheckTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *TrendCheckTS) configureDealFactory(dealFactory deals.DealFactory, config *trading_system.TrendCheckConfig) {
	dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
}

// loadTrendCheckConfig загружает TrendCheckConfig из файла
func loadTrendCheckConfig(path string) (*trading_system.TrendCheckConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config trading_system.TrendCheckConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *TrendCheckTS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
func (fts *TrendCheckTS) GetTickersForCache(ctx context.Context) ([]string, error) {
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

// calculateSMA вычисляет простое скользящее среднее для period баров назад от currentIdx (не включая currentIdx)
// Если i-period < 0, то берём от 0 до i (не включая i)
func calculateSMA(prices []*store.PriceCandle, currentIdx, period int) *float64 {
	if currentIdx <= 0 || len(prices) == 0 {
		return nil
	}

	startIdx := currentIdx - period
	if startIdx < 0 {
		startIdx = 0
	}
	available := currentIdx - startIdx
	if available <= 0 {
		return nil
	}

	var sum float64
	for i := startIdx; i < currentIdx; i++ {
		sum += prices[i].Close
	}
	sma := sum / float64(available)
	return &sma
}
