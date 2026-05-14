package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"log"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// DivFarmingTS реализует интерфейс TradingSystem для стратегии дивидендного фарминга
type DivFarmingTS struct {
	name            TradingSystemName
	dividendStore   store.DividendStore
	priceStore      store.PriceCandleStoreInterface
	dealFactory     deals.DealFactory
	reportGenerator *report.ReportGenerator
}

// NewDivFarmingTS создает новую торговую систему дивидендного фарминга
func NewDivFarmingTS(
	dividendStore store.DividendStore,
	priceStore store.PriceCandleStoreInterface,
	reportGenerator *report.ReportGenerator,
) *DivFarmingTS {
	return &DivFarmingTS{
		name:            DivFarmingSystemName,
		dividendStore:   dividendStore,
		priceStore:      priceStore,
		dealFactory:     deals.NewFactory(),
		reportGenerator: reportGenerator,
	}
}

// Name возвращает название торговой системы
func (mts *DivFarmingTS) Name() TradingSystemName {
	return mts.name
}

// Execute реализует интерфейс TradingSystem
// Логика:
//  1. Получить все дивиденды через DividendStore.GetBy с фильтром по дате (from-to)
//  2. Для каждого дивиденда:
//     a. Получить список Price{timeframe=1m} для даты cut-off
//     b. В ценах найти 5-ю цену начала дня (цена входа)
//     c. В ценах найти 5-ю цену конца дня (цена выхода)
//     d. Создать сделку на основе этих цен
func (mts *DivFarmingTS) Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error) {
	if config == nil {
		return nil, fmt.Errorf("trading config is nil")
	}

	if config.KeepPositionIf0DayIsNegative && config.KeepPeriod == 0 {
		return nil, fmt.Errorf("KeepPeriod should be > 0 if KeepPositionIf0DayIsNegative is true")
	}

	// Настройка deal factory с комиссией
	mts.configureDealFactory(config)

	// Получаем все дивиденды за период
	filter := store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}

	// Фильтр по брокеру (если указан в конфиге)
	if config.FilterByBroker != "" {
		filter.Broker = config.FilterByBroker
	}

	dividends, err := mts.dividendStore.GetBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get dividends: %w", err)
	}

	// Фильтруем blacklisted тикеры (исключаем их из списка)
	if len(config.Blacklist) > 0 {
		dividends = mts.filterByBlacklist(dividends, config.Blacklist)
	}

	var dealsList []*deals.Deal

	// Таймфрейм 1 минута
	timeframe1m := store.Timeframe1m

	divToDealMap := make(map[int64]*deals.Deal)
	capital := *config.StartCapital
	inc := 0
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
		dayEnd := time.Date(openPositionDate.Year(), openPositionDate.Month(), openPositionDate.Day(), 23, 59, 59, 0, time.UTC).
			Add(time.Duration(config.KeepPeriod) * 24 * time.Hour)

		priceFilter := store.PriceCandleFilter{
			Ticker:       &div.Ticker,
			Timeframe:    &timeframe1m,
			FromDatetime: &dayStart,
			ToDatetime:   &dayEnd,
			OrderBy:      "datetime ASC",
		}
		prices, err := mts.priceStore.FindBy(ctx, priceFilter)
		if err != nil {
			return nil, fmt.Errorf("failed to get prices for %s: %w", div.Ticker, err)
		}

		firstDayPrices := 0
		for _, price := range prices {
			if price.Datetime.Format(time.DateOnly) != dayStart.Format(time.DateOnly) {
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
		entryPrice := prices[config.EntryCandle-1]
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

		size := int64(capitalPerPosition / entryPrice.Close)

		endOfPriceSliceIdx := firstDayPrices - config.ExitCandle

		// Находим 5-ю цену с конца дня (цена выхода)
		exitPrice := prices[endOfPriceSliceIdx]

		// Если KeepPositionIf0DayIsNegative - false ИЛИ цена выхода < цена входа, то меняем индекс на последнюю цену в диапазоне
		if !config.KeepPositionIf0DayIsNegative || exitPrice.Close > entryPrice.Close {
			endOfPriceSliceIdx = len(prices) - config.ExitCandle
			// Находим 5-ю цену с конца дня (цена выхода)
			exitPrice = prices[endOfPriceSliceIdx]
		}

		exitPrice = prices[endOfPriceSliceIdx]

		var hist []*store.PriceCandle
		for i, price := range prices {
			if i > 4 && i < endOfPriceSliceIdx {
				hist = append(hist, &price)
			}
		}

		// Создаем сделку
		deal, err := mts.dealFactory.
			WithInPrice(entryPrice.Datetime, entryPrice.Close).
			WithOutPrice(exitPrice.Datetime, exitPrice.Close).
			WithSize(size).
			WithPositionPrices(hist).
			MakeDeal(div.Ticker, deals.ShortType)

		if err != nil {
			return nil, fmt.Errorf("failed to create deal for %s: %w", div.Ticker, err)
		}

		capital += deal.Profit

		divToDealMap[div.ID] = deal
		dealsList = append(dealsList, deal)
	}

	generateConfig := &report.GeneratorConfig{
		GeneralReportConfig: &report.GeneralReportConfig{DealList: dealsList},
		CapitalReportConfig: &report.CapitalReportConfig{DealList: dealsList},
		DivDispersionReportConfig: &report.DivDispersionReportConfig{
			StartCapital: *config.StartCapital,
			Dividends:    dividends,
			DivToDelMap:  divToDealMap,
		},
		DealListReportConfig: &report.DealListReportConfig{DealList: dealsList},
		Datetime:             time.Now(),
	}
	err = mts.reportGenerator.GenerateV2(ctx, "div_farming", generateConfig)
	if err != nil {
		log.Fatalf("failed to generate reports: %v", err)
	}

	return dealsList, nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (mts *DivFarmingTS) configureDealFactory(config *TradingConfig) {
	if config.CommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
	if config.MarginCommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithMarginCommission(*config.MarginCommissionRate)
	}
	if config.AbsoluteCommission != nil {
		mts.dealFactory = mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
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
