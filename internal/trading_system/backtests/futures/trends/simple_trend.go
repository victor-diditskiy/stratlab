package trends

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

// SimpleTrendPosition представляет позицию для SimpleTrendTS
type SimpleTrendPosition struct {
	Type          deals.DealType
	EntryPriceIdx int
	EntryPrices   []*store.PriceCandle
	ExitPriceIdx  int
	ExitPrices    []*store.PriceCandle
}

func (p *SimpleTrendPosition) IsOpened() bool {
	return p.EntryPrices != nil
}

func (p *SimpleTrendPosition) IsCompleted() bool {
	return p.EntryPrices != nil && p.ExitPrices != nil
}

// SimpleTrendTS реализует торговую систему для проверки трендов на фьючерсах.
// Стратегия: пересечение скользящих средних (MA Crossover).
// Короткая MA пересекает длинную MA снизу вверх → открыть LONG (закрыть SHORT)
// Короткая MA пересекает длинную MA сверху вниз → открыть SHORT (закрыть LONG)
type SimpleTrendTS struct {
	name            trading_system.TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	config          *trading_system.SimpleTrendConfig
}

// NewSimpleTrendTS создаёт новый экземпляр SimpleTrendTS с конфигом из файла
func NewSimpleTrendTS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
) (*SimpleTrendTS, error) {
	config, err := loadSimpleTrendConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load simple trend config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid simple trend config: %w", err)
	}

	return &SimpleTrendTS{
		name:          trading_system.SimpleTrendSystemName,
		securityStore: securityStore,
		dealFactory:   dealFactory,
		config:        config,
	}, nil
}

// Execute выполняет торговую систему на основе пересечения скользящих средних.
// При каждом пересечении shortMA и longMA закрывает текущую позицию (если есть)
// и открывает новую в направлении нового тренда.
func (fts *SimpleTrendTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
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
	var position *SimpleTrendPosition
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

			position = &SimpleTrendPosition{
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

		if position != nil {
			var shouldCloseByPriceAndSMAIntersect bool
			if position.Type == deals.LongType {
				if price.Close < *longMA {
					shouldCloseByPriceAndSMAIntersect = true
				}
			} else {
				if price.Close > *longMA {
					shouldCloseByPriceAndSMAIntersect = true
				}
			}

			// Обнаружено пересечение цены закрытия и короткой MA — закрываем текущую позицию (если есть)
			if shouldCloseByPriceAndSMAIntersect && position.IsOpened() && !position.IsCompleted() {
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

			// Отслеживаем MFE/MAE пока позиция открыта
			if position.IsOpened() && !position.IsCompleted() {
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
	}

	return dealsList, key, nil
}

// Clone возвращает копию SimpleTrendTS
func (fts *SimpleTrendTS) Clone() trading_system.TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := (*trading_system.SimpleTrendConfig)((*trading_system.TrendCheckConfig)(fts.config).Clone())
	return &SimpleTrendTS{
		name:            fts.name,
		securityStore:   fts.securityStore,
		gluedPriceCache: fts.gluedPriceCache,
		dealFactory:     dealFactory,
		config:          config,
	}
}

// Name возвращает название торговой системы
func (fts *SimpleTrendTS) Name() trading_system.TradingSystemName {
	return fts.name
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *SimpleTrendTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *SimpleTrendTS) ShouldSaveDeals() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingDeals
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *SimpleTrendTS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *SimpleTrendTS) LoadConfig(path string) (interface{}, error) {
	return loadSimpleTrendConfig(path)
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *SimpleTrendTS) ApplyConfig(config interface{}) error {
	simpleTrendConfig, ok := config.(*trading_system.SimpleTrendConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *SimpleTrendConfig, got %T", config)
	}
	fts.config = simpleTrendConfig
	return nil
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *SimpleTrendTS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *SimpleTrendTS) configureDealFactory(dealFactory deals.DealFactory, config *trading_system.SimpleTrendConfig) {
	dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
}

// loadSimpleTrendConfig загружает SimpleTrendConfig из файла
func loadSimpleTrendConfig(path string) (*trading_system.SimpleTrendConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config trading_system.SimpleTrendConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *SimpleTrendTS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
func (fts *SimpleTrendTS) GetTickersForCache(ctx context.Context) ([]string, error) {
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
// Проблема текущих SMA - при длинне 451 бар, берется посл индекс 450, от него считаемся начала свечи(SMA2) = 448,
// и берутся элементы 448, 449. Получается, что берется SMA со сдвигом на 1 бар назад.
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
