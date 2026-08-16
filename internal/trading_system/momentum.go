package trading_system

import (
	"context"
	"fmt"
	"os"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"gopkg.in/yaml.v3"
	"sort"
	"time"
)

// TickerMomentum представляет тикер со значением моментума для сортировки
type TickerMomentum struct {
	Ticker   string
	Momentum float64
}

// MomentumTS реализует интерфейс TradingSystem
type MomentumTS struct {
	name              TradingSystemName
	tradingDatesStore store.TradingDateStoreInterface
	momentumStore     store.MomentumStoreInterface
	priceStore        store.PriceCandleStoreInterface
	dealFactory       deals.DealFactory
	config            *MomentumConfig
	priceCache        *cache.PriceCachePool
	executions        *store.ExecutionStore
	dealStore         *store.DealStore
	reportGenerator   *report.ReportGenerator
}

// NewMomentumTS создаёт новую торговую систему momentum с конфигом из файла
func NewMomentumTS(
	configPath string,
	momentumStore store.MomentumStoreInterface,
	priceStore store.PriceCandleStoreInterface,
	tradingDatesStore store.TradingDateStoreInterface,
	executions *store.ExecutionStore,
	dealStore *store.DealStore,
	reportGenerator *report.ReportGenerator,
) (*MomentumTS, error) {
	config, err := loadMomentumConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load momentum config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid momentum config: %w", err)
	}
	mts := &MomentumTS{
		name:              MomentumSystem,
		momentumStore:     momentumStore,
		priceStore:        priceStore,
		tradingDatesStore: tradingDatesStore,
		dealFactory:       deals.NewFactory(),
		config:            config,
		executions:        executions,
		dealStore:         dealStore,
		reportGenerator:   reportGenerator,
	}

	return mts, nil
}

func (mts *MomentumTS) Clone() TradingSystem {
	return nil
}

// LoadConfig загружает MomentumConfig из файла
func (mts *MomentumTS) LoadConfig(path string) (interface{}, error) {
	return loadMomentumConfig(path)
}

// loadMomentumConfig загружает MomentumConfig из файла
func loadMomentumConfig(path string) (*MomentumConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config MomentumConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetConfig возвращает текущую торговую конфигурацию
func (mts *MomentumTS) GetConfig() interface{} {
	return mts.config
}

// ShouldSaveDeals возвращает значение из конфига
func (mts *MomentumTS) ShouldSaveDeals() bool {
	return getEnableSavingDeals(mts.config)
}

// ShouldSaveExecution возвращает значение из конфига
func (mts *MomentumTS) ShouldSaveExecution() bool {
	if mts.config == nil {
		return false
	}
	return mts.config.EnableSavingExecution
}

// Name возвращает название торговой системы
func (mts *MomentumTS) Name() TradingSystemName {
	return mts.name
}

// ApplyConfig применяет конфиг к существующей ТС
func (mts *MomentumTS) ApplyConfig(config interface{}) error {
	momentumConfig, ok := config.(*MomentumConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *MomentumConfig, got %T", config)
	}
	mts.config = momentumConfig
	return nil
}

// Execute реализует интерфейс TradingSystem
func (mts *MomentumTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	config := mts.config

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

	// Настраиваем deal factory с настройками комиссии
	mts.configureDealFactory(config)

	// Создаём пул кэшей — для каждого тикера свой кэш, загружается один раз
	priceCache := cache.NewPool(ctx, mts.priceStore, from, to, store.Timeframe1d)

	allDeals := make([]*store.Deal, 0)

	tradingDates, err := mts.tradingDatesStore.GetTradingDates(ctx)
	if err != nil {
		return nil, "", errors.Wrap(err, "failed to get trading dates")
	}

	capital := *config.StartCapital
	rebalanceDate := from
	for {
		// Получаем топовые акции по моментуму на начало интервала
		topTickers, err := mts.GetTopMomentumStocks(ctx, rebalanceDate)
		if err != nil {
			return nil, "", fmt.Errorf("Warning: Could not get top momentum stocks for %s: %v\n", rebalanceDate.Format("2006-01-02"), err)
		}

		if len(topTickers) == 0 {
			rebalanceDate = rebalanceDate.Add(24 * time.Hour)

			if rebalanceDate.Equal(to) || rebalanceDate.After(to) {
				break
			}

			continue
		}

		// Вычисляем дату выхода для этого периода перебалансировки
		exitDate := mts.getExitDate(rebalanceDate, config.RebalanceDays, to)
		if exitDate == nil {
			break
		}

		var profit float64

		// Создаём сделки для топовых тикеров
		for _, ticker := range topTickers {
			capitalPerPosition := capital / float64(config.TopN)

			// Получаем цену входа
			entryPrice, err := mts.getEntryPrice(priceCache, ticker, rebalanceDate)
			if err != nil {
				return nil, "", fmt.Errorf("Warning: Could not get entry price for %s: %v\n", ticker, err)
			}

			// Получаем цену выхода (с запасом на предыдущие дни, если не найдена)
			exitPrice, err := mts.getExitPrice(priceCache, ticker, *exitDate, entryPrice.Datetime)
			if err != nil {
				return nil, "", fmt.Errorf("Warning: Could not get exit price for %s: %v\n", ticker, err)
			}

			// Получаем историю цен для расчёта MFE/MAE
			priceHistory, err := mts.getPriceHistoryForPeriod(priceCache, ticker, entryPrice.Datetime, exitPrice.Datetime)
			if err != nil {
				return nil, "", fmt.Errorf("Warning: Could not get price history for %s: %v\n", ticker, err)
			}

			// Вычисляем размер
			size := int64(capitalPerPosition / entryPrice.Close)

			// Конвертируем тип сделки из строки в DealType
			dealType := deals.LongType
			if config.DealType == "short" {
				dealType = deals.ShortType
			}

			// Получаем свечи для входа (с запасом 30 свечей для расчёта проскальзывания)
			inCandles := priceCache.FindAfter(ticker, entryPrice.Datetime, 31)
			if len(inCandles) == 0 {
				return nil, "", fmt.Errorf("Warning: Could not get in candles for %s: %v\n", ticker, err)
			}

			// Получаем свечи для выхода (с запасом 30 свечей для расчёта проскальзывания)
			outCandles := priceCache.FindAfter(ticker, exitPrice.Datetime, 31)
			if len(outCandles) == 0 {
				return nil, "", fmt.Errorf("Warning: Could not get out candles for %s: %v\n", ticker, err)
			}

			// Создаём сделку (MFE и MAE будут рассчитаны в MakeDeal с использованием истории цен)
			deal, err := mts.dealFactory.
				WithInPrice(inCandles).
				WithOutPrice(outCandles).
				WithSize(size).
				WithPositionPrices(priceHistory).
				WithSlippage().
				MakeDeal(ticker, dealType)

			if err != nil {
				return nil, "", fmt.Errorf("Warning: Failed to create deal for %s: %v\n", ticker, err)
			}

			profit += deal.Profit
			allDeals = append(allDeals, deal)
		}

		capital += profit

		rebalanceDate = mts.getNextRebalanceDate(tradingDates, config.RebalanceDays, rebalanceDate, to)

		if rebalanceDate.Equal(to) || rebalanceDate.After(to) {
			break
		}
	}

	// Сортируем сделки по дате
	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	// Сохраняем сделки в БД, если включено в конфиге
	var executionID string
	if config.EnableSavingDeals && len(allDeals) > 0 {
		execID, err := mts.saveDealsToStore(ctx, allDeals, from, to)
		if err != nil {
			return nil, "", fmt.Errorf("failed to save deals: %w", err)
		}
		executionID = execID
	}

	// Сохраняем отчёты в БД
	if executionID != "" && mts.reportGenerator != nil {
		generateConfig := &report.GeneratorConfig{
			GeneralReportConfig: &report.GeneralReportConfig{DealList: allDeals},
			CapitalReportConfig: &report.CapitalReportConfig{DealList: allDeals},
			Datetime:            time.Now(),
		}
		if err := mts.reportGenerator.GenerateAndSave(ctx, "momentum", generateConfig, executionID); err != nil {
			fmt.Printf("failed to save reports to store: %v\n", err)
		}
	}

	return allDeals, "", nil
}

func (mts *MomentumTS) getNextRebalanceDate(tradingDates *store.TradingDates, rebalanceInterval int, curDate, to time.Time) time.Time {
	rebalanceDate := curDate.Add(time.Duration(rebalanceInterval) * 24 * time.Hour)
	for {
		_, ok := tradingDates.DatesMap[rebalanceDate.Format(time.RFC3339)]
		if ok {
			return rebalanceDate
		}

		rebalanceDate = rebalanceDate.Add(24 * time.Hour)

		if rebalanceDate.After(to) {
			return to
		}
	}
}

// configureDealFactory настраивает deal factory с настройками комиссии
func (mts *MomentumTS) configureDealFactory(config *MomentumConfig) {
	mts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.CommissionRate != nil {
		mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
}

// getExitDate возвращает дату выхода для заданной даты входа
func (mts *MomentumTS) getExitDate(entryDate time.Time, intervalDays int, maxDate time.Time) *time.Time {
	exitDate := entryDate.AddDate(0, 0, intervalDays)
	if exitDate.After(maxDate) {
		return nil
	}
	return &exitDate
}

// getEntryPrice получает цену входа для тикера на конкретную дату через кэш
func (mts *MomentumTS) getEntryPrice(priceCache *cache.PriceCachePool, ticker string, entryDate time.Time) (*store.PriceCandle, error) {
	candle, ok := priceCache.FindExact(ticker, entryDate)
	if !ok {
		return nil, fmt.Errorf("no price found for %s on %v", ticker, entryDate)
	}

	return candle, nil
}

// getExitPrice получает цену выхода для тикера на конкретную дату с запасом через кэш
func (mts *MomentumTS) getExitPrice(priceCache *cache.PriceCachePool, ticker string, exitDate, entryDate time.Time) (*store.PriceCandle, error) {
	// Пробуем получить цену на дату выхода
	candle, ok := priceCache.FindExact(ticker, exitDate)
	if ok {
		return candle, nil
	}

	// Если цена не найдена, итерируемся назад до 30 дней
	for i := 1; i <= 30; i++ {
		previousDate := exitDate.AddDate(0, 0, -i)

		// Не уходим раньше даты входа
		if previousDate.Before(entryDate) {
			break
		}

		candle, ok = priceCache.FindExact(ticker, previousDate)
		if ok {
			fmt.Printf("Info: Using price from %s instead of %s for exit of %s\n",
				previousDate.Format("2006-01-02"), exitDate.Format("2006-01-02"), ticker)
			return candle, nil
		}
	}

	return nil, fmt.Errorf("no exit price found for %s between %v and %v", ticker, entryDate, exitDate)
}

// getPriceHistoryForPeriod получает все цены между датами входа и выхода через кэш
func (mts *MomentumTS) getPriceHistoryForPeriod(priceCache *cache.PriceCachePool, ticker string, entryDate, exitDate time.Time) ([]*store.PriceCandle, error) {
	result := priceCache.FindRange(ticker, entryDate, exitDate)
	if result == nil {
		return nil, fmt.Errorf("no price history found for %s between %v and %v", ticker, entryDate, exitDate)
	}
	return result, nil
}

// GetTopMomentumStocks возвращает топ N акций по моментуму на дату начала
func (mts *MomentumTS) GetTopMomentumStocks(ctx context.Context, date time.Time) ([]string, error) {
	config := mts.config

	var allMomentums []*store.Momentum
	var err error

	/**
	blackList := lo.MapKeys(config.Blacklist, func(item string, index int) R {

	})
	*/

	// Конвертируем MomentumRatio из конфига в store.MomentumRatio
	storeRatio := store.MomentumRatio(config.MomentumRatio)

	// Пробуем получить данные моментума на конкретную дату с фильтром по Ratio
	filter := store.NewMomentumFilter().
		WithDateRange(date, date).
		WithRatios([]store.MomentumRatio{storeRatio})

	allMomentums, err = mts.momentumStore.GetBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get momentum data for %s: %w", date.Format("2006-01-02"), err)
	}

	if len(allMomentums) == 0 {
		return []string{}, nil
	}

	// Строим маппинг тикера к значению моментума
	tickerMomentumMap := mts.buildTickerMomentumMap(allMomentums)

	if len(tickerMomentumMap) == 0 {
		return []string{}, nil
	}

	// Конвертируем мап в слайс для сортировки
	tickerMomentums := make([]TickerMomentum, 0, len(tickerMomentumMap))
	for ticker, momentum := range tickerMomentumMap {
		tickerMomentums = append(tickerMomentums, TickerMomentum{
			Ticker:   ticker,
			Momentum: momentum,
		})
	}

	// Сортируем по моментуму по убыванию
	sort.Slice(tickerMomentums, func(i, j int) bool {
		return tickerMomentums[i].Momentum > tickerMomentums[j].Momentum
	})

	// Фильтруем тикеры из чёрного списка
	if len(config.Blacklist) > 0 {
		blacklistMap := make(map[string]struct{}, len(config.Blacklist))
		for _, t := range config.Blacklist {
			blacklistMap[t] = struct{}{}
		}

		filtered := make([]TickerMomentum, 0, len(tickerMomentums))
		for _, tm := range tickerMomentums {
			if _, blocked := blacklistMap[tm.Ticker]; !blocked {
				filtered = append(filtered, tm)
			}
		}
		tickerMomentums = filtered
	}

	// Берём топ N
	topTickerMomentums := tickerMomentums
	if config.TopN > 0 && config.TopN < len(topTickerMomentums) {
		topTickerMomentums = tickerMomentums[:config.TopN]
	}

	// Извлекаем тикеры
	tickers := make([]string, len(topTickerMomentums))
	for i, tm := range topTickerMomentums {
		tickers[i] = tm.Ticker
	}

	return tickers, nil
}

// buildTickerMomentumMap создаёт маппинг тикера к значению моментума из записей моментума
func (mts *MomentumTS) buildTickerMomentumMap(momentums []*store.Momentum) map[string]float64 {
	config := mts.config
	tickerMap := make(map[string]float64)

	for _, momentum := range momentums {
		// Используем поле Value — ratio уже отфильтрован в запросе
		momentumValue := momentum.Value

		// Проверяем, соответствует ли моментум критериям входа
		if config.MinMomentumValue == nil || momentumValue >= *config.MinMomentumValue {
			if config.MaxMomentumValue == nil || momentumValue <= *config.MaxMomentumValue {
				// Если тикер встречается несколько раз, берём последнее значение
				if existing, exists := tickerMap[momentum.Ticker]; !exists || momentumValue > existing {
					tickerMap[momentum.Ticker] = momentumValue
				}
			}
		}
	}

	return tickerMap
}

// saveDealsToStore сохраняет execution и сделки в БД
// Возвращает executionID для использования в отчетах
func (mts *MomentumTS) saveDealsToStore(ctx context.Context, allDeals []*deals.Deal, from, to time.Time) (string, error) {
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
		IdempotencyKey: fmt.Sprintf("%s_%s_%s", mts.name, from.Format("2006-01-02"), to.Format("2006-01-02")),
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
	if err := mts.dealStore.SaveDeals(ctx, allDeals); err != nil {
		return "", fmt.Errorf("failed to save deals: %w", err)
	}

	return createdExec.ID, nil
}

// GetMomentumHistory возвращает историю моментума для тикера
func (mts *MomentumTS) GetMomentumHistory(ctx context.Context, ticker string, from, to time.Time) ([]*store.Momentum, error) {
	filter := store.NewMomentumFilter().
		WithTickers([]string{ticker}).
		WithDateRange(from, to)

	return mts.momentumStore.GetBy(ctx, filter)
}
