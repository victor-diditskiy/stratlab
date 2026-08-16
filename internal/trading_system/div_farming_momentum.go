package trading_system

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// DivFarmingMomentumTS реализует интерфейс TradingSystem для стратегии дивидендного фарминга с momentum
type DivFarmingMomentumTS struct {
	name            TradingSystemName
	dividendStore   store.DividendStore
	priceStore      store.PriceCandleStoreInterface
	priceCache      *cache.PriceCachePool
	dealFactory     deals.DealFactory
	reportGenerator *report.ReportGenerator
	config          *DivFarmingMomentumConfig
	executions      *store.ExecutionStore
	dealStore       *store.DealStore
}

// NewDivFarmingMomentumTS создает новую торговую систему дивидендного фарминга с momentum с конфигом из файла
func NewDivFarmingMomentumTS(
	configPath string,
	dividendStore store.DividendStore,
	priceStore store.PriceCandleStoreInterface,
	reportGenerator *report.ReportGenerator,
	executions *store.ExecutionStore,
	dealStore *store.DealStore,
) (*DivFarmingMomentumTS, error) {
	config, err := loadDivFarmingMomentumConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load div farming config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid div farming config: %w", err)
	}

	return &DivFarmingMomentumTS{
		name:            DivFarmingMomentumSystemName,
		dividendStore:   dividendStore,
		priceStore:      priceStore,
		dealFactory:     deals.NewFactory().WithDailyMFEMAE(),
		reportGenerator: reportGenerator,
		config:          config,
		executions:      executions,
		dealStore:       dealStore,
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
func (mts *DivFarmingMomentumTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	start := time.Now()
	config := mts.config

	if config.KeepPositionIf0DayIsNegative && config.KeepPeriod == 0 {
		return nil, "", fmt.Errorf("KeepPeriod should be > 0 if KeepPositionIf0DayIsNegative is true")
	}

	// Проверяем ключ идемпотентности до начала расчётов
	if config.EnableSavingDeals {
		key, _, err := config.GenerateKey()
		if err != nil {
			return nil, "", fmt.Errorf("failed to generate idempotency key: %w", err)
		}
		if key == "" {
			return nil, "", fmt.Errorf("idempotency key is empty: please configure idempotencyKey in config")
		}
	}

	// Извлекаем даты из конфига
	from, to := config.DateFrom, config.DateTo
	if from.IsZero() {
		from = time.Now().AddDate(0, -1, 0)
	}
	if to.IsZero() {
		to = time.Now()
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

		// Используем price cache если доступен
		var prices []*store.PriceCandle
		if mts.priceCache != nil {
			prices = mts.priceCache.FindRange(div.Ticker, dayStart, dayEnd)
		} else if mts.priceStore != nil {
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
		} else {
			continue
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

		priceBeforeCutOff := div.Amount * 100 / *div.Profit

		divGap := priceBeforeCutOff - entryPrice.Close

		divAmount := div.Amount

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
				hist = append(hist, price)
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

		size := int64(capitalPerPosition / entryPrice.Close)
		if config.EnableSlippage {
			size = min(size, mts.sumVolume(inCandles), mts.sumVolume(outCandles))
		}

		var dealType store.DealType
		if divAmount < divGap {
			dealType = store.DealTypeLong
		} else {
			dealType = store.DealTypeShort
		}
		// Создаем сделку (Long)
		deal, err := mts.dealFactory.
			WithInPrice(inCandles).
			WithOutPrice(outCandles).
			WithSize(size).
			WithPositionPrices(hist).
			MakeDeal(div.Ticker, dealType)

		if err != nil {
			return nil, "", fmt.Errorf("failed to create deal for %s: %w", div.Ticker, err)
		}

		capital += deal.Profit
		if capital < 0 {
			break
		}

		divToDealMap[div.ID] = deal
		dealsList = append(dealsList, deal)

		println(fmt.Sprintf("%f\t%s\t%s\tdiv-prof %.2f\tprof %.2f\t%.2f\tprof ref %.2f\tcoms %.2f\tslig %.2f",
			time.Now().Sub(start).Seconds(),
			div.Ticker,
			div.CutOffDate.Format(time.DateOnly),
			*div.Profit,
			deal.InPrice*float64(deal.Size),
			deal.Profit,
			deal.ProfitRel,
			deal.Commission,
			deal.SlippageRel,
		))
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

	// Generate reports only if reportGenerator is provided
	if mts.reportGenerator != nil {
		err = mts.reportGenerator.GenerateV2(ctx, "div_farming_momentum", generateConfig)
		if err != nil {
			log.Fatalf("failed to generate reports: %v", err)
		}
	}

	// Сохраняем execution и сделки в БД
	var executionID string
	if mts.config.EnableSavingDeals && len(dealsList) > 0 {
		key, _, err := config.GenerateKey()
		if err != nil {
			return nil, "", fmt.Errorf("failed to generate key: %w", err)
		}

		execID, err := mts.saveDealsToStore(ctx, key, dealsList, from, to)
		if err != nil {
			log.Printf("failed to save deals to store: %v", err)
		} else {
			executionID = execID
		}
	}

	// Сохраняем отчёты в БД
	if executionID != "" && mts.reportGenerator != nil {
		if err := mts.reportGenerator.GenerateAndSave(ctx, "div_farming_momentum", generateConfig, executionID); err != nil {
			log.Printf("failed to save reports to store: %v", err)
		}
	}

	return dealsList, "", nil
}

func (mts *DivFarmingMomentumTS) Clone() TradingSystem {
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (mts *DivFarmingMomentumTS) configureDealFactory(config *DivFarmingMomentumConfig) {
	if config.CommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
	if config.MarginCommissionRate != nil {
		mts.dealFactory = mts.dealFactory.WithMarginCommission(*config.MarginCommissionRate)
	}
	if config.AbsoluteCommission != nil {
		mts.dealFactory = mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.EnableSlippage {
		mts.dealFactory = mts.dealFactory.WithSlippage()
	}
}

// filterByBlacklist удаляет тикеры из blacklist из списка дивидендов
func (mts *DivFarmingMomentumTS) filterByBlacklist(dividends []*store.Dividend, blacklist []string) []*store.Dividend {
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

// getCandlesAfterDate возвращает свечи начиная с заданной даты с дополнительным буфером
func (mts *DivFarmingMomentumTS) getCandlesAfterDate(ctx context.Context, ticker string, date time.Time, extraCount int) ([]*store.PriceCandle, error) {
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

func (mts *DivFarmingMomentumTS) sumVolume(prices []*store.PriceCandle) int64 {
	var vol int64
	for _, price := range prices {
		vol += price.Vol
	}

	return vol
}

// saveDealsToStore сохраняет execution и сделки в БД
// Возвращает executionID для использования в отчетах
func (mts *DivFarmingMomentumTS) saveDealsToStore(ctx context.Context, idempotencyKey string, allDeals []*deals.Deal, from, to time.Time) (string, error) {
	// Вычисляем относительную прибыль
	var initialCapital float64
	if mts.config.StartCapital != nil {
		initialCapital = *mts.config.StartCapital
	}
	var profitRel float64
	if initialCapital > 0 {
		var totalProfit float64
		for _, d := range allDeals {
			totalProfit += d.Profit
		}
		profitRel = totalProfit / initialCapital
	}

	// Создаём execution
	exec := &store.TradingSystemExecution{
		TSName:         string(mts.name),
		IdempotencyKey: idempotencyKey,
		FromDate:       from,
		ToDate:         to,
		TotalDeals:     len(allDeals),
		ProfitRel:      profitRel,
	}

	createdExec, err := mts.executions.CreateExecution(ctx, exec)
	if err != nil {
		return "", fmt.Errorf("failed to create execution: %w", err)
	}

	// Устанавливаем ExecutionID для всех сделок
	for _, d := range allDeals {
		d.ExecutionID = createdExec.ID
	}

	// Сохраняем сделки
	err = mts.dealStore.SaveDeals(ctx, allDeals)
	if err != nil {
		return "", fmt.Errorf("failed to save deals: %w", err)
	}

	return createdExec.ID, nil
}

// GetConfig возвращает текущую торговую конфигурацию
func (mts *DivFarmingMomentumTS) GetConfig() any {
	return mts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (mts *DivFarmingMomentumTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(mts.config)
}

// ShouldSaveExecution возвращает значение из конфига
func (mts *DivFarmingMomentumTS) ShouldSaveExecution() bool {
	if mts.config == nil {
		return false
	}
	return mts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (mts *DivFarmingMomentumTS) LoadConfig(path string) (any, error) {
	return loadDivFarmingMomentumConfig(path)
}

// Name возвращает название торговой системы
func (mts *DivFarmingMomentumTS) Name() TradingSystemName {
	return mts.name
}

// ApplyConfig применяет конфиг к существующей ТС
func (mts *DivFarmingMomentumTS) ApplyConfig(config any) error {
	divConfig, ok := config.(*DivFarmingMomentumConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *DivFarmingMomentumConfig, got %T", config)
	}
	mts.config = divConfig
	return nil
}

// SetPriceCache устанавливает price cache для оптимизации запросов
func (mts *DivFarmingMomentumTS) SetPriceCache(priceCache *cache.PriceCachePool) {
	mts.priceCache = priceCache
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
// Использует dividendStore для получения списка тикеров с дивидендами
func (mts *DivFarmingMomentumTS) GetTickersForCache(ctx context.Context) ([]string, error) {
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

// loadDivFarmingMomentumConfig загружает DivFarmingMomentumConfig из файла
func loadDivFarmingMomentumConfig(path string) (*DivFarmingMomentumConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config DivFarmingMomentumConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

var _ TradingSystem = (*DivFarmingMomentumTS)(nil)
