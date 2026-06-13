package trading_system

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"os"

	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"gopkg.in/yaml.v3"
	"log"
	"time"
)

// FuturesSimpleTS реализует простую торговую систему для фьючерсов
type FuturesSimpleTS struct {
	name            TradingSystemName
	securityStore   store.SecuritiesStoreInterface
	priceStore      store.PriceCandleStoreInterface
	dealFactory     deals.DealFactory
	gluer           gluer.Gluer
	reportGenerator *report.ReportGenerator
	config          *FuturesSimpleConfig
	executions      *store.ExecutionStore
	dealStore       *store.DealStore
}

// NewFuturesSimpleTS создаёт новый экземпляр FuturesSimpleTS с конфигом из файла
func NewFuturesSimpleTS(
	configPath string,
	priceStore store.PriceCandleStoreInterface,
	securityStore store.SecuritiesStoreInterface,
	dealFactory deals.DealFactory,
	gluer gluer.Gluer,
	reportGenerator *report.ReportGenerator,
	executions *store.ExecutionStore,
	dealStore *store.DealStore,
) (*FuturesSimpleTS, error) {
	config, err := loadFuturesSimpleConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load futures simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid futures simple config: %w", err)
	}

	return &FuturesSimpleTS{
		name:            FuturesSimpleSystemName,
		priceStore:      priceStore,
		securityStore:   securityStore,
		dealFactory:     dealFactory,
		gluer:           gluer,
		reportGenerator: reportGenerator,
		config:          config,
		executions:      executions,
		dealStore:       dealStore,
	}, nil
}

// Execute выполняет простую торговую систему для фьючерсов
func (fts *FuturesSimpleTS) Execute(ctx context.Context) ([]*deals.Deal, error) {
	config := fts.config

	// Извлекаем даты из конфига
	var from, to time.Time
	if config.DateFrom != nil {
		from = *config.DateFrom
	}
	if from.IsZero() {
		from = time.Now().AddDate(0, -1, 0)
	}
	if config.DateTo != nil {
		to = *config.DateTo
	}
	if to.IsZero() {
		to = time.Now()
	}

	// Configure deal factory
	fts.configureDealFactory(config)

	securities, err := fts.securityStore.FindBy(ctx, store.SecurityFilter{
		InstrumentType:      config.InstrumentType,
		LastDayOfAppealFrom: &from,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find securities: %w", err)
	}

	securityMap := make(map[string]*store.Security)
	for _, security := range securities {
		securityMap[security.TradeCode] = security
	}

	var priceGroups []gluer.PriceGroup
	for _, security := range securities {
		prices, err := fts.priceStore.FindBy(ctx, store.PriceCandleFilter{
			Ticker:       lo.ToPtr(security.TradeCode),
			Timeframe:    lo.ToPtr(store.Timeframe1m),
			FromDatetime: &from,
			ToDate:       &to,
			OrderBy:      "datetime ASC",
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get prices for security %d: %w", security.ID, err)
		}

		priceGroups = append(priceGroups, gluer.PriceGroup{
			Security: security,
			Prices:   prices,
		})
	}

	gluedPrices := fts.gluer.Glue(priceGroups)

	dealsList := make([]*deals.Deal, 0)
	// map[price.Datetime.Format(RFC3339)]*store.PriceCandle*
	// var priceMap map[string]*store.PriceCandle
	// TODO creating map

	var startWindowSMA, endWindowSMA *float64
	var entryPriceIdx, exitPriceIdx int
	var entryPrices, exitPrices []store.PriceCandle
	var koef *float64
	// shouldOpenDeal := false

	var dealType *deals.DealType
	capital := *config.StartCapital
	for i, price := range gluedPrices {
		priceHour := price.Datetime.Hour()
		priceMin := price.Datetime.Minute()
		if priceHour == config.StartWindowTime.Hour && priceMin == config.StartWindowTime.Minute {
			startWindowSMA = calculateSMA(gluedPrices, i, 5)
			entryPriceIdx = i
		}

		if priceHour == config.EndWindowTime.Hour && priceMin == config.EndWindowTime.Minute {
			endWindowSMA = calculateSMA(gluedPrices, i, 5)
			exitPriceIdx = i

			if startWindowSMA != nil && endWindowSMA != nil && *startWindowSMA > 0 {
				koef = lo.ToPtr((*endWindowSMA - *startWindowSMA) / *startWindowSMA)
			}
		}

		if koef != nil && *koef != 0 && priceHour == config.OpenDealTime.Hour && priceMin == config.OpenDealTime.Minute {
			// Берём 30 свечей вперёд от текущей позиции
			endIdx := i + 30
			if endIdx > len(gluedPrices) {
				endIdx = len(gluedPrices)
			}
			// Наличие entryPrices фактически означает открытие сделки
			entryPrices = gluedPrices[i:endIdx]

			if *koef <= config.ShortThreshold {
				dealType = lo.ToPtr(deals.ShortType)
			} else if *koef >= config.LongThreshold {
				dealType = lo.ToPtr(deals.LongType)
			} else {
				println(fmt.Sprintf("%s, koef %.5f, short tr %.4f, long tr %.4f, skip deal", entryPrices[0].Datetime.Format(time.DateOnly), *koef, config.ShortThreshold, config.LongThreshold))

				entryPrices = nil
				exitPrices = nil
				koef = nil
				entryPriceIdx, exitPriceIdx = 0, 0
				continue
			}

			startWindowSMA, endWindowSMA = nil, nil
			koef = nil
		}

		if entryPrices != nil &&
			priceHour == config.CloseDealTime.Hour && priceMin == config.CloseDealTime.Minute {
			// Берём 30 свечей вперёд от текущей позиции
			endIdx := i + 30
			if endIdx > len(gluedPrices) {
				endIdx = len(gluedPrices)
			}
			exitPrices = gluedPrices[i:endIdx]

			if entryPrices[0].Ticker != exitPrices[0].Ticker {
				// Если тикеры цены входа и цены выхода не равны, значит произошла смена контракта и сделку открывать нельзя
				entryPrices = nil
				exitPrices = nil
				koef = nil
				entryPriceIdx, exitPriceIdx = 0, 0

				continue
			}
		}

		if entryPrices != nil && exitPrices != nil {
			ticker := entryPrices[0].Ticker

			capitalPerPosition := capital * *config.AllocationPerPosition

			/**
			  FOR SI
			  size := int64(capitalPerPosition / entryPrices[0].Close)
			*/
			/**
			  FOR CNY
			*/

			security := securityMap[price.Ticker]

			if security.PriceStep == nil {
				return nil, errors.Wrap(err, "price step should be set")
			}
			priceStep := *security.PriceStep

			size := int64(capitalPerPosition / (entryPrices[0].Close / priceStep))
			var history []store.PriceCandle
			if len(gluedPrices) < entryPriceIdx+exitPriceIdx {
				history = gluedPrices[entryPriceIdx:]
			} else {
				history = gluedPrices[entryPriceIdx:(entryPriceIdx + exitPriceIdx)]
			}

			// make deal
			// Создаем сделку
			deal, err := fts.dealFactory.
				WithInPrice(entryPrices).
				WithOutPrice(exitPrices).
				WithSize(size).
				WithPositionPrices(history).
				WithSecurity(security).
				MakeDeal(ticker, *dealType)

			if err != nil {
				return nil, fmt.Errorf("failed to make deal: %w", err)
			}

			dealsList = append(dealsList, deal)

			exitPrices = nil
			exitPriceIdx = 0
		}
	}

	generateConfig := &report.GeneratorConfig{
		GeneralReportConfig:  &report.GeneralReportConfig{DealList: dealsList},
		CapitalReportConfig:  &report.CapitalReportConfig{DealList: dealsList},
		DealListReportConfig: &report.DealListReportConfig{DealList: dealsList},
		Datetime:             time.Now(),
	}

	// Generate reports only if reportGenerator is provided
	if fts.reportGenerator != nil {
		err = fts.reportGenerator.GenerateV2(ctx, string(fts.name), generateConfig)
		if err != nil {
			log.Fatalf("failed to generate reports: %v", err)
		}
	}

	// Сохраняем сделки в БД, если включено в конфиге
	var executionID string
	if config.EnableSavingDeals && len(dealsList) > 0 {
		execID, err := fts.saveDealsToStore(ctx, dealsList, from, to)
		if err != nil {
			return nil, fmt.Errorf("failed to save deals: %w", err)
		}
		executionID = execID
	}

	// Сохраняем отчёты в БД
	if executionID != "" && fts.reportGenerator != nil {
		if err := fts.reportGenerator.GenerateAndSave(ctx, string(fts.name), generateConfig, executionID); err != nil {
			log.Printf("failed to save reports to store: %v", err)
		}
	}

	return dealsList, nil
}

// saveDealsToStore сохраняет execution и сделки в БД
// Возвращает executionID для использования в отчетах
func (fts *FuturesSimpleTS) saveDealsToStore(ctx context.Context, allDeals []*deals.Deal, from, to time.Time) (string, error) {
	config := fts.config

	// Вычисляем относительную прибыль
	var initialCapital float64
	if config.StartCapital != nil {
		initialCapital = *config.StartCapital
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
		TSName:         string(fts.name),
		IdempotencyKey: fmt.Sprintf("%s_%s_%s", fts.name, from.Format("2006-01-02"), to.Format("2006-01-02")),
		FromDate:       from,
		ToDate:         to,
		TotalDeals:     len(allDeals),
		ProfitRel:      profitRel,
	}

	createdExec, err := fts.executions.CreateExecution(ctx, exec)
	if err != nil {
		return "", fmt.Errorf("failed to create execution: %w", err)
	}

	// Устанавливаем ExecutionID для всех сделок
	for _, d := range allDeals {
		d.ExecutionID = createdExec.ID
	}

	// Сохраняем сделки
	if err := fts.dealStore.SaveDeals(ctx, allDeals); err != nil {
		return "", fmt.Errorf("failed to save deals: %w", err)
	}

	return createdExec.ID, nil
}

// GetConfig возвращает текущую торговую конфигурацию
func (fts *FuturesSimpleTS) GetConfig() interface{} {
	return fts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (fts *FuturesSimpleTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(fts.config)
}

// LoadConfig загружает конфиг из файла
func (fts *FuturesSimpleTS) LoadConfig(path string) (interface{}, error) {
	return loadFuturesSimpleConfig(path)
}

// Name возвращает название торговой системы
func (fts *FuturesSimpleTS) Name() TradingSystemName {
	return fts.name
}

// ApplyConfig применяет конфиг к существующей ТС
func (fts *FuturesSimpleTS) ApplyConfig(config interface{}) error {
	futuresSimpleConfig, ok := config.(*FuturesSimpleConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesSimpleConfig, got %T", config)
	}
	fts.config = futuresSimpleConfig
	return nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (fts *FuturesSimpleTS) configureDealFactory(config *FuturesSimpleConfig) {
	fts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		fts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
}

// getPriceAtTime получает цену на заданное время
func (fts *FuturesSimpleTS) getPriceAtTime(ctx context.Context, ticker string, date time.Time, timeConfig *TimeConfig) (*store.PriceCandle, error) {
	if timeConfig == nil {
		return fts.getEntryPrice(ctx, ticker, date)
	}

	targetTime := time.Date(date.Year(), date.Month(), date.Day(), timeConfig.Hour, timeConfig.Minute, 0, 0, time.UTC)
	tickerFilter := ticker

	filter := store.PriceCandleFilter{
		Ticker:       &tickerFilter,
		FromDatetime: &targetTime,
		ToDatetime:   &targetTime,
		Limit:        1,
		OrderBy:      "datetime ASC",
	}

	candles, err := fts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get price at time: %w", err)
	}

	if len(candles) == 0 {
		// Fallback to closest price
		return fts.getEntryPrice(ctx, ticker, date)
	}

	return &candles[0], nil
}

// getEntryPrice получает цену входа
func (fts *FuturesSimpleTS) getEntryPrice(ctx context.Context, ticker string, date time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &date,
		Limit:    1,
		OrderBy:  "datetime ASC",
	}

	candles, err := fts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price: %w", err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s from %v", ticker, date)
	}

	return &candles[0], nil
}

// getPriceHistory получает все цены между датами входа и выхода
func (fts *FuturesSimpleTS) getPriceHistory(ctx context.Context, ticker string, entryDate, exitDate time.Time) ([]*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &entryDate,
		ToDate:   &exitDate,
		OrderBy:  "datetime ASC",
	}

	candles, err := fts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

// getCandlesAfterDate возвращает свечи начиная с заданной даты с дополнительным буфером
func (fts *FuturesSimpleTS) getCandlesAfterDate(ctx context.Context, ticker string, date time.Time, extraCount int) ([]*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:       &tickerFilter,
		FromDatetime: &date,
		OrderBy:      "datetime ASC",
	}

	candles, err := fts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get candles after %s for %s: %w", date, ticker, err)
	}

	count := 1 + extraCount
	if len(candles) > count {
		candles = candles[:count]
	}

	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

// loadFuturesSimpleConfig загружает FuturesSimpleConfig из файла
func loadFuturesSimpleConfig(path string) (*FuturesSimpleConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config FuturesSimpleConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// calculateSMA вычисляет простое скользящее среднее для period баров назад от currentIdx (не включая currentIdx)
// Если i-period < 0, то берём от 0 до i (не включая i)
func calculateSMA(prices []store.PriceCandle, currentIdx, period int) *float64 {
	if currentIdx <= 0 || len(prices) == 0 {
		return nil
	}

	// Определяем startIdx: i-period (не включая i)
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
