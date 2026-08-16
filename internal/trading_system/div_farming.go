package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/tariff/margin"
	"gopkg.in/yaml.v3"
	"os"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// DivFarmingTS реализует интерфейс TradingSystem для стратегии дивидендного фарминга
type DivFarmingTS struct {
	name            TradingSystemName
	dividendStore   store.DividendStore
	priceStore      store.PriceCandleStoreInterface
	priceCache      *cache.PriceCachePool
	dealFactory     deals.DealFactory
	reportGenerator *report.ReportGenerator
	config          *DivFarmingConfig
}

// NewDivFarmingTS создает новую торговую систему дивидендного фарминга с конфигом из файла
func NewDivFarmingTS(
	configPath string,
	dividendStore store.DividendStore,
	priceStore store.PriceCandleStoreInterface,
	reportGenerator *report.ReportGenerator,
) (*DivFarmingTS, error) {
	config, err := loadDivFarmingConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load div farming config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid div farming config: %w", err)
	}

	return &DivFarmingTS{
		name:            DivFarmingSystemName,
		dividendStore:   dividendStore,
		priceStore:      priceStore,
		dealFactory:     deals.NewFactory().WithDailyMFEMAE(),
		reportGenerator: reportGenerator,
		config:          config,
	}, nil
}

// Execute реализует интерфейс TradingSystem
// Логика:
//  1. Получить все дивиденды через DividendStore.GetBy с фильтром по дате (from-to)
//  2. Для каждого дивиденда:
//     a. Получить список Price{timeframe=1m} для даты cut-off
//     b. В ценах найти 5-ю цену начала дня (цена входа)
//     c. В ценах найти 5-ю цену конца дня (цена выхода)
//     d. Создать сделку на основе этих цен
func (mts *DivFarmingTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	//	start := time.Now()
	config := mts.config

	// Извлекаем даты из конфига
	from, to := config.DateFrom, config.DateTo
	if from.IsZero() {
		from = time.Now().AddDate(0, -1, 0)
	}
	if to.IsZero() {
		to = time.Now()
	}

	if config.KeepPositionIf0DayIsNegative && config.KeepPeriod == 0 {
		return nil, "", fmt.Errorf("KeepPeriod should be > 0 if KeepPositionIf0DayIsNegative is true")
	}

	// Price cache используется если установлен явно (через SetPriceCache)

	// Настройка deal factory с комиссией
	mts.configureDealFactory(config)

	// Получаем все дивиденды за период
	filter := store.DividendFilter{
		FromDate:       &from,
		ToDate:         &to,
		OrderBy:        store.OrderByCutOffDate,
		OrderDirection: store.OrderAsc,
	}

	// Фильтр по брокеру (если указан в конфиге)
	if config.FilterByBroker != "" {
		filter.Broker = config.FilterByBroker
	}

	dividends, err := mts.dividendStore.GetBy(ctx, filter)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get dividends: %w", err)
	}

	// Фильтруем blacklisted тикеры (исключаем их из списка)
	if len(config.Blacklist) > 0 {
		dividends = mts.filterByBlacklist(dividends, config.Blacklist)
	}

	dealsList := make([]*deals.Deal, 0, len(dividends))

	// Таймфрейм 1 минута
	timeframe1m := store.Timeframe1m

	divToDealMap := make(map[int64]*deals.Deal, len(dividends))
	capital := *config.StartCapital
	inc := 0

	if config.DivSizeFrom != nil && config.DivSizeTo != nil {
		dividends = mts.filterByDivSize(dividends, *config.DivSizeFrom, *config.DivSizeTo)
	}

	for _, div := range dividends {
		inc++

		capitalPerPosition := capital * *config.AllocationPerPosition

		// Получаем 1м цены для даты cut-off
		cutOffDate := div.CutOffDate
		openPositionDate := cutOffDate.Add(24 * time.Hour)
		if config.OpenAfterCutOffDays != 0 {
			openPositionDate = openPositionDate.Add(time.Duration(config.OpenAfterCutOffDays) * 24 * time.Hour)
		}
		dayStart := time.Date(openPositionDate.Year(), openPositionDate.Month(), openPositionDate.Day(), 0, 0, 0, 0, time.UTC)

		if config.OpenPositionAfterWeekend {
			for {
				if dayStart.Weekday() == time.Sunday || dayStart.Weekday() == time.Saturday {
					dayStart = dayStart.Add(24 * time.Hour)
				} else {
					break
				}
			}
		}

		dayEnd := time.Date(openPositionDate.Year(), openPositionDate.Month(), openPositionDate.Day(), 23, 59, 59, 0, time.UTC).
			Add(time.Duration(config.KeepPeriod) * 24 * time.Hour)

		if config.ClosePositionBeforeWeekend {
			for {
				if dayEnd.Weekday() == time.Sunday || dayEnd.Weekday() == time.Saturday {
					dayEnd = dayEnd.Add(-24 * time.Hour)
				} else {
					break
				}
			}
		} else if !config.ClosePositionBeforeWeekend && config.ClosePositionAfterWeekend {
			for {
				if dayEnd.Weekday() == time.Sunday || dayEnd.Weekday() == time.Saturday {
					dayEnd = dayEnd.Add(24 * time.Hour)
				} else {
					break
				}
			}
		}

		// Используем price cache если доступен
		var prices []*store.PriceCandle
		if mts.priceCache != nil {
			prices = mts.priceCache.FindRange(div.Ticker, dayStart, dayEnd)
		} else {
			priceFilter := store.PriceCandleFilter{
				Ticker:       &div.Ticker,
				Timeframe:    &timeframe1m,
				FromDatetime: &dayStart,
				ToDatetime:   &dayEnd,
				OrderBy:      "datetime ASC",
			}
			rawPrices, err := mts.priceStore.FindBy(ctx, priceFilter)
			if err != nil {
				return nil, "", fmt.Errorf("failed to get prices for %s: %w", div.Ticker, err)
			}
			// Конвертируем в указатели
			prices = make([]*store.PriceCandle, len(rawPrices))
			for i := range rawPrices {
				prices[i] = &rawPrices[i]
			}
		}

		firstDayPrices := 0
		for _, price := range prices {
			pdt := price.Datetime

			if !(pdt.Year() == dayStart.Year() && pdt.Month() == dayStart.Month() && pdt.Day() == dayStart.Day()) {
				//if price.Datetime.Format(time.DateOnly) != dayStart.Format(time.DateOnly) {
				break
			}

			firstDayPrices++
		}
		if firstDayPrices < 240 {
			// Недостаточно цен за день, пропускаем дивиденд
			continue
		}

		if config.OnlyMorningSession {
			if prices[0].Datetime.Hour() >= 10 {
				continue
			}
		}

		// Находим 5-ю цену начала дня (цена входа)
		entryPrice := prices[config.EntryCandle]
		priceInc := 0
		if config.SkipMorningSession {
			for _, price := range prices {
				if price.Datetime.Hour() < 10 {
					continue
				}

				priceInc++
				if priceInc == config.EntryCandle {
					entryPrice = price
					break
				}
			}
		}

		endOfPriceSliceIdx := firstDayPrices - config.ExitCandle

		if endOfPriceSliceIdx <= config.EntryCandle {
			// Пропускаем сделку, если свеча выхода более ранняя свечи входа
			continue
		}

		// Находим 5-ю цену с конца дня (цена выхода)
		exitPrice := prices[endOfPriceSliceIdx-1]

		// Если KeepPositionIf0DayIsNegative - false ИЛИ цена выхода < цена входа, то меняем индекс на последнюю цену в диапазоне
		if !config.KeepPositionIf0DayIsNegative || exitPrice.Close > entryPrice.Close {
			endOfPriceSliceIdx = len(prices) - config.ExitCandle
			// Находим 5-ю цену с конца дня (цена выхода)
			exitPrice = prices[endOfPriceSliceIdx-1]
		}

		hist := make([]*store.PriceCandle, 0, endOfPriceSliceIdx)
		for i, price := range prices {
			if i > 4 && i < endOfPriceSliceIdx {
				hist = append(hist, price)
			}
		}

		if config.CutOffByProfit != nil {
			for i, priceCandle := range hist {
				localProfit := (entryPrice.Close - priceCandle.Close) / entryPrice.Close

				if localProfit > *config.CutOffByProfit {
					exitPrice = priceCandle
					hist = hist[:i]
					break
				}
			}
		}

		// Get candles for entry (with 30 extra candles for slippage calculation)
		inCandles, err := mts.getCandlesAfterDate(ctx, div.Ticker, entryPrice.Datetime, config.EntryCandle)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get in candles for %s: %w", div.Ticker, err)
		}

		// Get candles for exit (with 30 extra candles for slippage calculation)
		outCandles, err := mts.getCandlesAfterDate(ctx, div.Ticker, exitPrice.Datetime, config.ExitCandle)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get out candles for %s: %w", div.Ticker, err)
		}

		alignedCapital := capitalPerPosition
		if config.AlignPositionByAlfaTariff {
			threshold := config.ChangePositionSizeByAlfaTariffThreshold
			if threshold <= 0 {
				threshold = 0.5 // По умолчанию 50%
			}
			recommendedSize := margin.RecommendedPositionSize(capitalPerPosition, threshold)
			alignedCapital = float64(recommendedSize)
		}
		size := int64(alignedCapital / entryPrice.Close)
		if config.EnableSlippage {
			size = min(size, mts.sumVolume(inCandles), mts.sumVolume(outCandles))
		}

		if size < 1 {
			size = 1
		}

		// Создаем сделку
		deal, err := mts.dealFactory.
			WithInPrice(inCandles).
			WithOutPrice(outCandles).
			WithSize(size).
			WithPositionPrices(hist).
			MakeDeal(div.Ticker, deals.ShortType)

		if err != nil {
			return nil, "", fmt.Errorf("failed to create deal for %s: %w", div.Ticker, err)
		}

		capital += deal.Profit
		if capital < 0 {
			break
		}

		divToDealMap[div.ID] = deal
		dealsList = append(dealsList, deal)

		/**
		profitVal := 0.0
		if div.Profit != nil {
			profitVal = *div.Profit
		}
		println(fmt.Sprintf("%f\t%s\t%s\tdiv-prof %.2f\tprof %.2f\t%.2f\tprof ref %.2f\tcoms %.2f\tslig %.2f",
			time.Now().Sub(start).Seconds(),
			div.Ticker,
			div.CutOffDate.Format(time.DateOnly),
			profitVal,
			deal.InPrice*float64(deal.Size),
			deal.Profit,
			deal.ProfitRel,
			deal.Commission,
			deal.SlippageRel,
		))

		*/
	}

	return dealsList, "", nil
}

func (mts *DivFarmingTS) Clone() TradingSystem {
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (mts *DivFarmingTS) configureDealFactory(config *DivFarmingConfig) {
	// Маржинальная комиссия: взаимоисключающие настройки
	// Если MarginCommissionAlfaBroker == true, используем тарифы Alfa
	// Иначе используем стандартный marginCommissionRate
	if config.MarginCommissionAlfaBroker {
		mts.dealFactory = mts.dealFactory.WithAlfaBroker(true)
	} else if config.MarginCommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithMarginCommission(*config.MarginCommissionRate)
	}

	if config.CommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
	if config.AbsoluteCommission != nil {
		mts.dealFactory = mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.EnableSlippage {
		mts.dealFactory = mts.dealFactory.WithSlippage()
	}
}

// filterByBlacklist удаляет тикеры из blacklist из списка дивидендов
func (mts *DivFarmingTS) filterByBlacklist(dividends []*store.Dividend, blacklist []string) []*store.Dividend {
	blacklistMap := make(map[string]bool)
	for _, t := range blacklist {
		blacklistMap[t] = true
	}

	var result []*store.Dividend
	for _, d := range dividends {
		if !blacklistMap[d.Ticker] {
			result = append(result, d)
		}
	}
	return result
}

func (mts *DivFarmingTS) filterByDivSize(dividends []*store.Dividend, divSizeFrom, divSizeTo float64) []*store.Dividend {
	var divs []*store.Dividend
	for _, div := range dividends {
		if div.Profit == nil {
			continue
		}

		if *div.Profit < divSizeFrom {
			continue
		}

		if *div.Profit >= divSizeTo {
			continue
		}

		divs = append(divs, div)
	}

	return divs
}

// getCandlesAfterDate возвращает свечи начиная с заданной даты с дополнительным буфером
func (mts *DivFarmingTS) getCandlesAfterDate(ctx context.Context, ticker string, date time.Time, extraCount int) ([]*store.PriceCandle, error) {
	if mts.priceCache != nil {
		return mts.priceCache.FindAfter(ticker, date, 1+extraCount), nil
	}

	if mts.priceStore == nil {
		return nil, fmt.Errorf("no price store available")
	}

	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:       &tickerFilter,
		FromDatetime: &date,
		OrderBy:      "datetime ASC",
	}

	candles, err := mts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get candles after %s for %s: %w", date, ticker, err)
	}

	// Берём запрошенное количество свечей (свеча даты + дополнительные)
	count := 1 + extraCount
	if len(candles) > count {
		candles = candles[:count]
	}

	// Конвертируем в указатели
	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

func (mts *DivFarmingTS) sumVolume(prices []*store.PriceCandle) int64 {
	var vol int64
	for _, price := range prices {
		vol += price.Vol
	}

	return vol
}

// GetConfig возвращает текущую торговую конфигурацию
func (mts *DivFarmingTS) GetConfig() interface{} {
	return mts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (mts *DivFarmingTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(mts.config)
}

// ShouldSaveExecution возвращает значение из конфига
func (mts *DivFarmingTS) ShouldSaveExecution() bool {
	if mts.config == nil {
		return false
	}
	return mts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (mts *DivFarmingTS) LoadConfig(path string) (interface{}, error) {
	return loadDivFarmingConfig(path)
}

// Name возвращает название торговой системы
func (mts *DivFarmingTS) Name() TradingSystemName {
	return mts.name
}

// ApplyConfig применяет конфиг к существующей ТС
func (mts *DivFarmingTS) ApplyConfig(config interface{}) error {
	divConfig, ok := config.(*DivFarmingConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *DivFarmingConfig, got %T", config)
	}
	mts.config = divConfig
	return nil
}

// SetPriceCache устанавливает price cache для оптимизации запросов
func (mts *DivFarmingTS) SetPriceCache(priceCache *cache.PriceCachePool) {
	mts.priceCache = priceCache
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
// Использует dividendStore для получения списка тикеров с дивидендами
func (mts *DivFarmingTS) GetTickersForCache(ctx context.Context) ([]string, error) {
	config := mts.config
	if config == nil {
		return nil, fmt.Errorf("config is not set")
	}

	from, to := config.DateFrom, config.DateTo
	if from.IsZero() {
		from = time.Now().AddDate(0, -1, 0)
	}
	if to.IsZero() {
		to = time.Now()
	}

	dividends, err := mts.dividendStore.GetBy(ctx, store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get dividends: %w", err)
	}

	// Собираем уникальные тикеры
	tickerSet := make(map[string]struct{})
	for _, d := range dividends {
		tickerSet[d.Ticker] = struct{}{}
	}

	tickers := make([]string, 0, len(tickerSet))
	for t := range tickerSet {
		tickers = append(tickers, t)
	}

	return tickers, nil
}

// loadDivFarmingConfig загружает DivFarmingConfig из файла
func loadDivFarmingConfig(path string) (*DivFarmingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config DivFarmingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}
