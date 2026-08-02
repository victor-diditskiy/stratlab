package trading_system

import (
	"context"
	"fmt"
	"os"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"gopkg.in/yaml.v3"
	"sort"
	"time"
)

// SimpleTS реализует простую торговую систему, которая торгует тикеры из конфига
type SimpleTS struct {
	name            TradingSystemName
	priceStore      store.PriceCandleStoreInterface
	priceCache      *cache.PriceCachePool
	dealFactory     deals.DealFactory
	config          *SimpleConfig
	executions      *store.ExecutionStore
	dealStore       *store.DealStore
	reportGenerator *report.ReportGenerator
}

// NewSimpleTS создаёт новый экземпляр SimpleTS с конфигом из файла
func NewSimpleTS(
	configPath string,
	priceStore store.PriceCandleStoreInterface,
	executions *store.ExecutionStore,
	dealStore *store.DealStore,
) (*SimpleTS, error) {
	config, err := loadSimpleConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load simple config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid simple config: %w", err)
	}

	return &SimpleTS{
		name:        SimpleTradingSystemName,
		priceStore:  priceStore,
		dealFactory: deals.NewFactory(),
		config:      config,
		executions:  executions,
		dealStore:   dealStore,
	}, nil
}

// loadSimpleConfig загружает SimpleConfig из файла
func loadSimpleConfig(path string) (*SimpleConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config SimpleConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetConfig возвращает текущую торговую конфигурацию
func (sts *SimpleTS) GetConfig() interface{} {
	return sts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (sts *SimpleTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(sts.config)
}

// ShouldSaveExecution возвращает значение из конфига
func (sts *SimpleTS) ShouldSaveExecution() bool {
	if sts.config == nil {
		return false
	}
	return sts.config.EnableSavingExecution
}

// LoadConfig загружает конфиг из файла
func (sts *SimpleTS) LoadConfig(path string) (interface{}, error) {
	return loadSimpleConfig(path)
}

// Name возвращает название торговой системы
func (sts *SimpleTS) Name() TradingSystemName {
	return sts.name
}

// ApplyConfig применяет конфиг к существующей ТС
func (sts *SimpleTS) ApplyConfig(config interface{}) error {
	simpleConfig, ok := config.(*SimpleConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *SimpleConfig, got %T", config)
	}
	sts.config = simpleConfig
	return nil
}

// Execute выполняет простую торговую систему
// Создаёт сделки для всех настроенных тикеров с использованием цен входа и выхода из диапазона дат
func (sts *SimpleTS) Execute(ctx context.Context) ([]*deals.Deal, error) {
	config := sts.config

	// Извлекаем даты из конфига
	from, to := time.Time{}, time.Time{}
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

	// Use tickers from config
	tradeTickers := config.Tickers
	if len(tradeTickers) == 0 {
		return nil, fmt.Errorf("no tickers provided")
	}

	// Configure deal factory
	sts.configureDealFactory(config)

	allDeals := make([]*deals.Deal, 0)

	// For SimpleTS: create a deal for each ticker using first and last available prices
	for _, ticker := range tradeTickers {
		deal, err := sts.createDealForTicker(ctx, ticker, from, to)
		if err != nil {
			fmt.Printf("Warning: Could not create deal for %s: %v\n", ticker, err)
			continue
		}

		if deal != nil {
			allDeals = append(allDeals, deal)
		}
	}

	// Sort deals by date
	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	// Сохраняем сделки в БД, если включено в конфиге
	var executionID string
	if config.EnableSavingDeals && len(allDeals) > 0 {
		execID, err := sts.saveDealsToStore(ctx, allDeals, from, to)
		if err != nil {
			return nil, fmt.Errorf("failed to save deals: %w", err)
		}
		executionID = execID
	}

	// Сохраняем отчёты в БД
	if executionID != "" && sts.reportGenerator != nil {
		generateConfig := &report.GeneratorConfig{
			GeneralReportConfig: &report.GeneralReportConfig{DealList: allDeals},
			CapitalReportConfig: &report.CapitalReportConfig{DealList: allDeals},
			Datetime:            time.Now(),
		}
		if err := sts.reportGenerator.GenerateAndSave(ctx, "simple", generateConfig, executionID); err != nil {
			fmt.Printf("failed to save reports to store: %v\n", err)
		}
	}

	return allDeals, nil
}

// saveDealsToStore сохраняет execution и сделки в БД
// saveDealsToStore сохраняет execution и сделки в БД
// Возвращает executionID для использования в отчетах
func (sts *SimpleTS) saveDealsToStore(ctx context.Context, allDeals []*deals.Deal, from, to time.Time) (string, error) {
	config := sts.config

	// Вычисляем относительную прибыль
	var initialCapital float64
	if config.Size > 0 {
		// Для простой ТС используем size * средняя цена как капитал
		initialCapital = float64(config.Size) * 1000 // примерная оценка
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
		TSName:         string(sts.name),
		IdempotencyKey: fmt.Sprintf("%s_%s_%s", sts.name, from.Format("2006-01-02"), to.Format("2006-01-02")),
		FromDate:       from,
		ToDate:         to,
		TotalDeals:     len(allDeals),
		ProfitRel:      profitRel,
	}

	createdExec, err := sts.executions.CreateExecution(ctx, exec)
	if err != nil {
		return "", fmt.Errorf("failed to create execution: %w", err)
	}

	// Устанавливаем ExecutionID для всех сделок
	for _, d := range allDeals {
		d.ExecutionID = createdExec.ID
	}

	// Сохраняем сделки
	if err := sts.dealStore.SaveDeals(ctx, allDeals); err != nil {
		return "", fmt.Errorf("failed to save deals: %w", err)
	}

	return createdExec.ID, nil
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (sts *SimpleTS) configureDealFactory(config *SimpleConfig) {
	sts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		sts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.CommissionRate != nil {
		sts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
}

// createDealForTicker создаёт одну сделку для тикера
func (sts *SimpleTS) createDealForTicker(ctx context.Context, ticker string, from, to time.Time) (*deals.Deal, error) {
	config := sts.config

	// Get entry price (first available price at or after from)
	entryPrice, err := sts.getEntryPrice(ctx, ticker, from)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price: %w", err)
	}

	// Get exit price (last available price at or before to)
	exitPrice, err := sts.getExitPrice(ctx, ticker, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get exit price: %w", err)
	}

	// Get price history for MFE/MAE calculation
	priceHistory, err := sts.getPriceHistory(ctx, ticker, entryPrice.Datetime, exitPrice.Datetime)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	// Convert deal type string to DealType
	dealType := deals.LongType
	if config.DealType == "short" {
		dealType = deals.ShortType
	}

	// Get candles for entry (with 30 extra candles for slippage calculation)
	inCandles, err := sts.getCandlesAfterDate(ctx, ticker, entryPrice.Datetime, 30)
	if err != nil {
		return nil, fmt.Errorf("failed to get in candles: %w", err)
	}

	// Get candles for exit (with 30 extra candles for slippage calculation)
	outCandles, err := sts.getCandlesAfterDate(ctx, ticker, exitPrice.Datetime, 30)
	if err != nil {
		return nil, fmt.Errorf("failed to get out candles: %w", err)
	}

	// Create deal
	deal, err := sts.dealFactory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(config.Size).
		WithPositionPrices(priceHistory).
		MakeDeal(ticker, dealType)

	if err != nil {
		return nil, fmt.Errorf("failed to create deal: %w", err)
	}

	return deal, nil
}

// getEntryPrice получает первую цену в или после указанной даты
func (sts *SimpleTS) getEntryPrice(ctx context.Context, ticker string, from time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &from,
		Limit:    1,
		OrderBy:  "datetime ASC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price: %w", err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s from %v", ticker, from)
	}

	return &candles[0], nil
}

// getExitPrice получает последнюю цену в или до указанной даты
func (sts *SimpleTS) getExitPrice(ctx context.Context, ticker string, to time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	toDate := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC)
	filter := store.PriceCandleFilter{
		Ticker:  &tickerFilter,
		ToDate:  &toDate,
		Limit:   1,
		OrderBy: "datetime DESC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get exit price: %w", err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s before %v", ticker, to)
	}

	return &candles[0], nil
}

// getPriceHistory получает все цены между датами входа и выхода
func (sts *SimpleTS) getPriceHistory(ctx context.Context, ticker string, entryDate, exitDate time.Time) ([]*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &entryDate,
		ToDate:   &exitDate,
		OrderBy:  "datetime ASC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	// Convert to pointers
	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

// getCandlesAfterDate возвращает свечи начиная с заданной даты с дополнительным буфером
func (sts *SimpleTS) getCandlesAfterDate(ctx context.Context, ticker string, date time.Time, extraCount int) ([]*store.PriceCandle, error) {
	// Используем кэш если доступен
	if sts.priceCache != nil {
		cached := sts.priceCache.FindAfter(ticker, date, 1+extraCount)
		if len(cached) > 0 {
			return cached, nil
		}
	}

	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:       &tickerFilter,
		FromDatetime: &date,
		OrderBy:      "datetime ASC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get candles after %s for %s: %w", date, ticker, err)
	}

	// Take the requested number of candles (date candle + extra)
	count := 1 + extraCount
	if len(candles) > count {
		candles = candles[:count]
	}

	// Convert to pointers
	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

// SetPriceCache устанавливает price cache для оптимизации запросов
func (sts *SimpleTS) SetPriceCache(priceCache *cache.PriceCachePool) {
	sts.priceCache = priceCache
}

// GetTickersForCache возвращает тикеры для прогрева кэша цен
// Использует тикеры из конфига
func (sts *SimpleTS) GetTickersForCache(ctx context.Context) ([]string, error) {
	_ = ctx // not needed - tickers are in config
	config := sts.config
	if config == nil {
		return nil, fmt.Errorf("config is not set")
	}

	if len(config.Tickers) == 0 {
		return nil, fmt.Errorf("no tickers in config")
	}

	return config.Tickers, nil
}
