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

// FilteredTrendV1Position представляет позицию для FilteredTrendV1TS
type FilteredTrendV1Position struct {
	Type          deals.DealType
	EntryPriceIdx int
	EntryPrices   []*store.PriceCandle
	ExitPriceIdx  int
	ExitPrices    []*store.PriceCandle
}

func (p *FilteredTrendV1Position) IsOpened() bool {
	return p.EntryPrices != nil
}

func (p *FilteredTrendV1Position) IsCompleted() bool {
	return p.EntryPrices != nil && p.ExitPrices != nil
}

// FilteredTrendV1TS реализует торговую систему для проверки трендов на фьючерсах.
// Стратегия: пересечение скользящих средних (MA Crossover).
// Короткая MA пересекает длинную MA снизу вверх → открыть LONG (закрыть SHORT)
// Короткая MA пересекает длинную MA сверху вниз → открыть SHORT (закрыть LONG)
// Выход - По обратному пересечению не ранее сделующего дня
type FilteredTrendV1TS struct {
	name            trading_system.TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	gluedPriceCache *cache.GluedPriceCachePool
	dealFactory     deals.DealFactory
	config          *trading_system.FilteredTrendV1Config
}

// NewFilteredTrendV1TS создаёт новый экземпляр FilteredTrendV1TS с конфигом из файла
func NewFilteredTrendV1TS(
	configPath string,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
) (*FilteredTrendV1TS, error) {
	config, err := loadFilteredTrendV1Config(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load filtered trend v1 config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid filtered trend v1 config: %w", err)
	}

	return &FilteredTrendV1TS{
		name:          trading_system.FilteredTrendV1SystemName,
		securityStore: securityStore,
		dealFactory:   dealFactory,
		config:        config,
	}, nil
}

// Execute выполняет торговую систему на основе пересечения скользящих средних.
// При каждом пересечении shortMA и longMA закрывает текущую позицию (если есть)
// и открывает новую в направлении нового тренда.
func (fts *FilteredTrendV1TS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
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
	var position *FilteredTrendV1Position
	var prevBullish *bool
	var maxMFE, maxMAE float64
	var maxMFEDate, maxMAEDate time.Time

	var currentDealDate *string
	for i, price := range gluedPrices {
		if currentDealDate != nil && *currentDealDate != price.Date {
			currentDealDate = nil
		}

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
			skipClosingOnMorningDeal := config.SkipClosingOnMorningSession && price.Datetime.Hour() < 10
			skipClosingOnEveningDeal := config.SkipClosingOnEveningSession && price.Datetime.Hour() > 19
			skipClosingDeal := skipClosingOnMorningDeal || skipClosingOnEveningDeal
			// Обнаружено пересечение MA — закрываем текущую позицию (если есть)

			exitTime := (price.Datetime.Hour() == 15 && price.Datetime.Minute() == 00)
			if exitTime && !skipClosingDeal && currentDealDate == nil && position != nil && position.IsOpened() && !position.IsCompleted() {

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
						WithBars(position.ExitPriceIdx-position.EntryPriceIdx).
						WithSize(size).
						WithPositionPrices(history).
						WithMAEMFE(maxMFE, maxMFEDate, maxMAE, maxMAEDate).
						WithSecurity(security).
						MakeDeal(ticker, position.Type)

					if err != nil {
						return nil, "", fmt.Errorf("failed to make deal: %w", err)
					}

					position = nil
					capital += deal.Profit
					dealsList = append(dealsList, deal)
				} else {
					position = nil
				}
			}

			if position != nil {
				continue
			}

			skipOpeningOnMorningDeal := config.SkipOpeningOnMorningSession && price.Datetime.Hour() < 10
			skipOpeningOnEveningDeal := config.SkipOpeningOnEveningSession && price.Datetime.Hour() > 19
			if skipOpeningOnMorningDeal || skipOpeningOnEveningDeal {
				continue
			}

			if !(price.Datetime.Hour() == 15 && price.Datetime.Minute() == 0) {
				continue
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

			position = &FilteredTrendV1Position{
				Type:          dealType,
				EntryPriceIdx: i,
				EntryPrices:   gluedPrices[i:endIdx],
			}
			maxMFE = 0
			maxMAE = 0
			maxMFEDate = time.Time{}
			maxMAEDate = time.Time{}

			currentDealDate = lo.ToPtr(position.EntryPrices[0].Date)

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

// Clone возвращает копию FilteredTrendV1TS
func (fts *FilteredTrendV1TS) Clone() trading_system.TradingSystem {
	dealFactory := fts.dealFactory.Clone().Reset()
	config := (*trading_system.FilteredTrendV1Config)((*trading_system.TrendCheckConfig)(fts.config).Clone())
	return &FilteredTrendV1TS{
		name:            fts.name,
		securityStore:   fts.securityStore,
		gluedPriceCache: fts.gluedPriceCache,
		dealFactory:     dealFactory,
		config:          config,
	}
}

// Name возвращает название торговой системы
func (fts *FilteredTrendV1TS) Name() trading_system.TradingSystemName {
	return fts.name
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *FilteredTrendV1TS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FilteredTrendV1TS) ShouldSaveDeals() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingDeals
}

// ShouldSaveExecution возвращает значение из конфига
func (fts *FilteredTrendV1TS) ShouldSaveExecution() bool {
	if fts.config == nil {
		return false
	}
	return fts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (fts *FilteredTrendV1TS) LoadConfig(path string) (interface{}, error) {
	return loadFilteredTrendV1Config(path)
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FilteredTrendV1TS) ApplyConfig(config interface{}) error {
	filteredTrendV1Config, ok := config.(*trading_system.FilteredTrendV1Config)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FilteredTrendV1Config, got %T", config)
	}
	fts.config = filteredTrendV1Config
	return nil
}

// SetGluedPriceCache устанавливает кэш склеенных цен
func (fts *FilteredTrendV1TS) SetGluedPriceCache(gluedPriceCache *cache.GluedPriceCachePool) {
	fts.gluedPriceCache = gluedPriceCache
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *FilteredTrendV1TS) configureDealFactory(dealFactory deals.DealFactory, config *trading_system.FilteredTrendV1Config) {
	dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
}

// loadFilteredTrendV1Config загружает FilteredTrendV1Config из файла
func loadFilteredTrendV1Config(path string) (*trading_system.FilteredTrendV1Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config trading_system.FilteredTrendV1Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetInstrumentType возвращает тип инструмента для кэша склеенных цен
func (fts *FilteredTrendV1TS) GetInstrumentType() string {
	if fts.config == nil {
		return ""
	}
	return fts.config.InstrumentType
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
func (fts *FilteredTrendV1TS) GetTickersForCache(ctx context.Context) ([]string, error) {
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
