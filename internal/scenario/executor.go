package scenario

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// ExecutionResult результат выполнения одной комбинации
type ExecutionResult struct {
	Code  string
	Deals []*deals.Deal
	Error error
}

// ResultItem хранит результат одной комбинации для batch отчёта
type ResultItem struct {
	Code     string
	DealList []*deals.Deal
}

// Executor выполняет сценарии
type Executor struct {
	tsFactory         *tsfactory.Factory
	tsExecutor        trading_system.TSExecutorInterface
	reportGen         *report.ReportGenerator
	securitiesStore   store.SecuritiesStoreInterface
	dividendStore     store.DividendStore
	priceCandleStore  store.PriceCandleStoreInterface
	priceCache        *cache.PriceCachePool
	enablePriceCache  bool
	priceCacheWorkers int
}

type tsFactoryFunc func(baseConfig string) (trading_system.TradingSystem, error)

var tsFactories = make(map[string]tsFactoryFunc)

// RegisterTradingSystem регистрирует фабрику для типа ТС
func RegisterTradingSystem(tsType string, factory tsFactoryFunc) {
	tsFactories[tsType] = factory
}

// NewExecutorWithTSExecutor создаёт новый Executor с TSExecutor
func NewExecutorWithTSExecutor(
	securitiesStore store.SecuritiesStoreInterface,
	dividendStore store.DividendStore,
	priceCandleStore store.PriceCandleStoreInterface,
	tsExecutor trading_system.TSExecutorInterface,
	tsFactory *tsfactory.Factory,
) *Executor {
	return &Executor{
		securitiesStore:   securitiesStore,
		dividendStore:     dividendStore,
		priceCandleStore:  priceCandleStore,
		tsFactory:         tsFactory,
		tsExecutor:        tsExecutor,
		enablePriceCache:  true,
		priceCacheWorkers: 5,
	}
}

// SetEnablePriceCache устанавливает флаг использования кэша цен
func (e *Executor) SetEnablePriceCache(enabled bool) {
	e.enablePriceCache = enabled
}

// SetPriceCacheWorkers устанавливает количество воркеров для прогрева кэша
func (e *Executor) SetPriceCacheWorkers(workers int) {
	if workers > 0 {
		e.priceCacheWorkers = workers
	}
}

// ExecuteWithPeriod выполняет сценарий с указанным периодом
func (e *Executor) ExecuteWithPeriod(ctx context.Context, config *ScenarioConfig, from, to time.Time) error {
	return e.execute(ctx, config, from, to)
}

// Execute выполняет сценарий (использует даты из конфига или дефолтные)
func (e *Executor) Execute(ctx context.Context, config *ScenarioConfig) error {
	var from, to time.Time
	var err error

	if config.DateFrom != "" {
		from, err = time.Parse("2006-01-02", config.DateFrom)
		if err != nil {
			return fmt.Errorf("invalid from_date: %w", err)
		}
	} else {
		from = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	if config.DateTo != "" {
		to, err = time.Parse("2006-01-02", config.DateTo)
		if err != nil {
			return fmt.Errorf("invalid to_date: %w", err)
		}
	} else {
		to = time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	}

	return e.execute(ctx, config, from, to)
}

func (e *Executor) execute(ctx context.Context, config *ScenarioConfig, from, to time.Time) error {
	t1 := time.Now()
	enabledScenarios := config.GetEnabledScenarios()

	if len(enabledScenarios) == 0 {
		return fmt.Errorf("no enabled scenarios")
	}

	// Предварительный прогрев кэша цен для тикеров с дивидендами
	if e.enablePriceCache {
		if err := e.prewarmPriceCache(ctx, from, to); err != nil {
			log.Printf("WARNING: failed to prewarm price cache: %v", err)
		}

		println(fmt.Sprintf("Prewarm price cache takes %f seconds", time.Now().Sub(t1).Seconds()))
	}

	// Собираем все результаты для batch отчёта
	allResults := make([]ResultItem, 0)

	for _, scenario := range enabledScenarios {
		log.Printf("Executing scenario: %s", scenario.Name)

		// Получаем TS из tsFactory или tsExecutor
		var ts trading_system.TradingSystem
		if e.tsFactory != nil {
			availableTradingSystems := e.tsFactory.GetTradingSystems()
			for _, availableTS := range availableTradingSystems {
				if scenario.TradingSystem == string(availableTS.Name()) {
					ts = availableTS
				}
			}
		}

		if ts == nil {
			return fmt.Errorf("not found trading system %s", scenario.TradingSystem)
		}

		tsConfig := ts.GetConfig()

		if tsWithCache, ok := ts.(interface{ SetPriceCache(*cache.PriceCachePool) }); ok {
			tsWithCache.SetPriceCache(e.priceCache)
		}

		// Генерируем комбинации
		combinations := BuildCombinationsWithValues(scenario.Parameters)
		log.Printf("Generated %d combinations", len(combinations))

		// Выполняем для каждой комбинации
		for i, combo := range combinations {
			log.Printf("  Combination: %s", strings.Replace(combo.Code, "\n", "; ", -1))

			// Пропускаем если нет TS
			if ts == nil || tsConfig == nil {
				log.Printf("    WARNING: no trading system, skipping")
				continue
			}

			// Клонируем конфиг и применяем параметры
			clonedConfig, err := CloneConfig(tsConfig)
			if err != nil {
				log.Printf("    ERROR: failed to clone config: %v", err)
				continue
			}

			err = ApplyParams(clonedConfig, combo.Params)
			if err != nil {
				log.Printf("    ERROR: failed to apply params: %v", err)
				continue
			}

			// Конвертируем даты в float64 для ApplyParams
			dateParams := map[string]any{
				"date_from": float64(from.Unix()),
				"date_to":   float64(to.Unix()),
			}
			if err := ApplyParams(clonedConfig, dateParams); err != nil {
				log.Printf("    ERROR: failed to apply date params: %v", err)
				continue
			}

			err = ts.ApplyConfig(clonedConfig)
			if err != nil {
				log.Printf("failed to apply config to TS %s: %v", ts.Name(), err)
				continue
			}

			log.Printf("Combination %d/%d %s", i+1, len(combinations), combo.Code)

			// Выполняем ТС через executor или напрямую
			var dealList []*deals.Deal
			result, err := e.tsExecutor.Execute(ctx, ts)
			if err != nil {
				return errors.Wrapf(err, "failed to execute ts %s", ts.Name())
			}
			dealList = result.Deals

			allResults = append(allResults, ResultItem{
				Code:     combo.Code,
				DealList: dealList,
			})
		}
	}

	println(fmt.Sprintf("Generate %d scenarios takes %f seconds", len(enabledScenarios), time.Now().Sub(t1).Seconds()))

	return nil
}

// prewarmPriceCache предварительно прогревает кэш цен для тикеров с дивидендами
func (e *Executor) prewarmPriceCache(ctx context.Context, from, to time.Time) error {
	// Получаем тикеры с дивидендами в периоде from..to
	dividendTickers, err := e.getDividendTickers(ctx, from, to)
	if err != nil {
		return fmt.Errorf("failed to get dividend tickers: %w", err)
	}

	if len(dividendTickers) == 0 {
		log.Printf("No dividend tickers found for prewarming")
		return nil
	}

	log.Printf("Prewarming price cache for %d dividend tickers with %d workers", len(dividendTickers), e.priceCacheWorkers)

	// Создаём пул кэшей (используем 1m для DivFarmingTS)
	e.priceCache = cache.NewPool(ctx, e.priceCandleStore, from, to, store.Timeframe1m)

	// Ограничитель параллельности
	sem := make(chan struct{}, e.priceCacheWorkers)
	var wg sync.WaitGroup

	// Запускаем обработку для каждого тикера
	for _, ticker := range dividendTickers {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			sem <- struct{}{}        // захватываем слот
			defer func() { <-sem }() // освобождаем слот

			candles := e.priceCache.FindRange(t, from, to)
			if candles != nil {
				log.Printf("  Prewarmed %s: %d candles", t, len(candles))
			} else {
				log.Printf("  WARNING: no candles for %s", t)
			}
		}(ticker)
	}

	wg.Wait()

	log.Printf("Price cache prewarming completed")
	return nil
}

// getDividendTickers возвращает список тикеров с дивидендами в периоде
func (e *Executor) getDividendTickers(ctx context.Context, from, to time.Time) ([]string, error) {
	dividends, err := e.dividendStore.GetBy(ctx, store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	})
	if err != nil {
		return nil, err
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

// generateIndividualReport генерирует индивидуальный отчёт для комбинации
func (e *Executor) generateIndividualReport(tsName, code string, dealList []*deals.Deal) {
	// TODO: Пока не генерируем - нужна логика
	_ = tsName
	_ = code
	_ = dealList
}

// generateBatchReport генерирует агрегированный отчёт
func (e *Executor) generateBatchReport(tsName trading_system.TradingSystemName, results []ResultItem) {
	batchConfig := &report.GeneralBatchReportConfig{
		Batches: make([]report.GeneralBatchReportItem, 0, len(results)),
	}

	for _, r := range results {
		batchConfig.Batches = append(batchConfig.Batches, report.GeneralBatchReportItem{
			Code:     r.Code,
			DealList: r.DealList,
		})
	}

	err := e.reportGen.GenerateV2(context.Background(), string(tsName), &report.GeneratorConfig{
		GeneralBatchReportConfig: batchConfig,
		Datetime:                 time.Now(),
	})
	if err != nil {
		log.Printf("ERROR: failed to generate batch report: %v", err)
		return
	}

	// Запись в файл - нужно добавить
	log.Printf("Batch report generated with %d combinations", len(results))
}
