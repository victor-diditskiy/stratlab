package scenario

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"

	tsconfig "github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// ExecutionResult результат выполнения одной комбинации
type ExecutionResult struct {
	Code  string
	Deals []*deals.Deal
	Error error
}

// ResultItem хранит результат одной комбинации для batch отчёта
type ResultItem struct {
	GeneralReport  *store.GeneralReportData
	MetricsContext *store.MetricsContext
	Code           string
	DealList       []*deals.Deal
}

// Executor выполняет сценарии
type Executor struct {
	tsFactory          *tsfactory.Factory
	tsExecutor         trading_system.TSExecutorInterface
	reportGen          *report.ReportGenerator
	securitiesStore    store.SecuritiesStoreInterface
	dividendStore      store.DividendStore
	priceCandleStore   store.PriceCandleStoreInterface
	priceCache         *cache.PriceCachePool
	gluedPriceCache    *cache.GluedPriceCachePool
	priceCacheWorkers  int
	combinationWorkers int
	config             *ScenarioConfig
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
		priceCacheWorkers: 5,
	}
}

// SetEnablePriceCache устанавливает режим использования кэша цен (для обратной совместимости)
// nil - не прогревать кэш, "default" - прогревать кэш тикеров
// Примечание: для совместимости с тестами не устанавливаем config, чтобы сохранить старое поведение
func (e *Executor) SetEnablePriceCache(enabled bool) {
	//nolint: staticcheck // для обратной совместимости с тестами
	if !enabled {
		// Не делаем ничего - PriceCache останется nil
	} else {
		// Включаем режим по умолчанию - только кэш тикеров
		e.config = &ScenarioConfig{PriceCache: nil}
	}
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
		from, err = e.parseDate(config.DateFrom)
		if err != nil {
			return errors.Wrap(err, "failed to parse date_from")
		}
	} else {
		from = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	if config.DateTo != "" {
		to, err = e.parseDate(config.DateTo)
		if err != nil {
			return fmt.Errorf("failed to parse date_to: %w", err)
		}
	} else {
		to = time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	}

	return e.execute(ctx, config, from, to)
}

func (e *Executor) parseDate(strDate string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", strDate)
	if err != nil {
		return time.Time{}, errors.Wrap(err, "invalid date: ")
	}
	return date, nil
}

func (e *Executor) execute(ctx context.Context, config *ScenarioConfig, from, to time.Time) error {
	t1 := time.Now()
	enabledScenarios := config.GetEnabledScenarios()

	if len(enabledScenarios) == 0 {
		return fmt.Errorf("no enabled scenarios")
	}

	// Определяем количество воркеров для комбинаций
	combinationWorkers := config.CombinationWorkers
	if combinationWorkers <= 0 {
		combinationWorkers = 1 // по умолчанию последовательно
	}

	// Сначала проверяем что все ТС существуют
	for i, scenario := range enabledScenarios {
		// Пропускаем проверку если tsFactory nil (для обратной совместимости с тестами)
		if e.tsFactory != nil {
			_, err := e.getTSByName(scenario.TradingSystem)
			if err != nil {
				return errors.Wrapf(err, "not found trading system for #%d %s", i, scenario.Name)
			}
		}
	}

	if config.PriceCache != nil && *config.PriceCache == "default" {
		// Прогрев кэша в зависимости от PriceCache
		for _, scenario := range enabledScenarios {
			ts, err := e.getTSByName(scenario.TradingSystem)
			if err != nil {
				return fmt.Errorf("ts %s not found for scenario %s", scenario.TradingSystem, scenario.Name)
			}

			// Прогреваем кэш тикеров для каждой ТС
			err = e.prewarmPriceCache(ctx, ts, from, to)
			if err != nil {
				log.Printf("WARNING: failed to prewarm price cache for %s: %v", ts.Name(), err)
			}
		}
	}

	// Прогреваем кэш склеенных цен для фьючерсов
	if config.PriceCache != nil && *config.PriceCache == "futures" {
		if err := e.prewarmGluedPriceCache(ctx, config, from, to); err != nil {
			log.Printf("WARNING: failed to prewarm glued price cache: %v", err)
		}
	}

	// Сохраняем конфиг для использования в execute()
	e.config = config
	e.combinationWorkers = combinationWorkers

	combinationsCounter := 0
	// Мьютекс для защиты мапы idempotency keys

	for i, scenario := range enabledScenarios {
		log.Printf("Executing scenario: %s", scenario.Name)

		ts, err := e.getTSByName(scenario.TradingSystem)
		if err != nil {
			return errors.Wrapf(err, "not found trading system for #%d %s", i, scenario.Name)
		}

		tsConfig := ts.GetConfig()

		// Генерируем комбинации
		combinations := BuildCombinationsWithValues(scenario.Parameters)
		combinationsCounter += len(combinations)

		log.Printf("Generated %d combinations", len(combinations))

		// Атомарный счётчик для порядка вывода
		combinationIndex := int64(0)
		skipped := int64(0)

		if combinationWorkers <= 1 {
			// Последовательное выполнение (обратная совместимость)
			for j, combo := range combinations {
				err := e.executeCombination(ctx, ts, tsConfig, combo, from, to, int64(j+1), int64(len(combinations)), &skipped)
				if err != nil {
					return err
				}
			}
		} else {
			// Первая ошибка останавливает подачу новых combinations и возвращается caller.
			workerCtx, cancel := context.WithCancel(ctx)
			comboChan := make(chan Combination)
			var wg sync.WaitGroup
			var firstErr error
			var errorOnce sync.Once

			// Запускаем воркеры
			for w := 0; w < combinationWorkers; w++ {
				wg.Add(1)

				ts := ts.Clone()
				go func() {
					defer wg.Done()
					for {
						select {
						case <-workerCtx.Done():
							return
						case combo, ok := <-comboChan:
							if !ok || workerCtx.Err() != nil {
								return
							}
							idx := atomic.AddInt64(&combinationIndex, 1)
							if err := e.executeCombination(workerCtx, ts, tsConfig, combo, from, to, idx, int64(len(combinations)), &skipped); err != nil {
								errorOnce.Do(func() {
									firstErr = fmt.Errorf("scenario %s combination %s: %w", scenario.Name, combo.Code, err)
									cancel()
								})
								return
							}
						}
					}
				}()
			}

		produce:
			for _, combo := range combinations {
				select {
				case <-workerCtx.Done():
					break produce
				case comboChan <- combo:
				}
			}
			close(comboChan)

			wg.Wait()
			cancel()
			if firstErr != nil {
				return firstErr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}

	println(fmt.Sprintf("Generate %d scenarios with %d combinations took %f seconds", len(enabledScenarios), combinationsCounter, time.Now().Sub(t1).Seconds()))

	return nil
}

// executeCombination выполняет одну комбинацию
func (e *Executor) executeCombination(
	ctx context.Context,
	ts tsconfig.TradingSystem,
	tsConfig any,
	combo Combination,
	from, to time.Time,
	idx int64,
	total int64,
	skipped *int64,
) (resultErr error) {
	defer func() {
		if r := recover(); r != nil {
			resultErr = fmt.Errorf("panic while executing combination %s: %v", combo.Code, r)
		}
	}()

	//println(fmt.Sprintf("Combination %s", strings.Replace(combo.Code, "\n", "; ", -1)))

	// Пропускаем если нет TS
	if ts == nil || tsConfig == nil {
		log.Printf("    WARNING: no trading system, skipping")
		return nil
	}

	// Клонируем конфиг и применяем параметры
	clonedConfig, err := CloneConfig(tsConfig)
	if err != nil {
		return fmt.Errorf("clone config: %w", err)
	}

	err = ApplyParams(clonedConfig, combo.Params)
	if err != nil {
		return fmt.Errorf("apply parameters: %w", err)
	}

	dateFromStr, ok := combo.Params["date_from"]
	if ok {
		from, err = e.parseDate(dateFromStr.(string))
		if err != nil {
			return errors.Wrapf(err, "failed to parse date_from from combination %s", combo.Code)
		}
	}

	dateToStr, ok := combo.Params["date_to"]
	if ok {
		to, err = e.parseDate(dateToStr.(string))
		if err != nil {
			return errors.Wrapf(err, "failed to parse date_to from combination %s", combo.Code)
		}
	}

	// Конвертируем даты в float64 для ApplyParams
	dateParams := map[string]any{
		"date_from": float64(from.Unix()),
		"date_to":   float64(to.Unix()),
	}

	// TODO: здесь парсин дат из конфига сценария и прокинуть в конфиг ТС
	if err := ApplyParams(clonedConfig, dateParams); err != nil {
		return fmt.Errorf("apply date parameters: %w", err)
	}

	err = ts.ApplyConfig(clonedConfig)
	if err != nil {
		return fmt.Errorf("apply config to TS %s: %w", ts.Name(), err)
	}

	// Выполняем ТС через executor
	result, err := e.tsExecutor.Execute(ctx, ts)
	if err != nil {
		return errors.Wrapf(err, "failed to execute ts %s for combination %s", ts.Name(), strings.Replace(combo.Code, "\n", "; ", -1))
	}

	if result == nil {
		return errors.New("TS executor returned no result")
	}
	if result.Execution == nil && ts.ShouldSaveExecution() && result.IdempotencyKey != "" {
		return errors.New("TS executor returned no persisted execution")
	}

	isSkipped := result.IsSkipped
	if isSkipped {
		atomic.AddInt64(skipped, 1)
	}

	// Логируем результат
	log.Printf("  Combination %d/%d/%d: %s", idx, *skipped, total, strings.Replace(combo.Code, "\n", "; ", -1))

	return nil
}

func (e *Executor) getTSByName(tsName string) (tsconfig.TradingSystem, error) {
	// Пропускаем если tsFactory nil (для обратной совместимости с тестами)
	if e.tsFactory == nil {
		return nil, fmt.Errorf("not found trading system %s", tsName)
	}

	availableTradingSystems := e.tsFactory.GetTradingSystems()
	for _, availableTS := range availableTradingSystems {
		if tsName == string(availableTS.Name()) {
			return availableTS, nil
		}
	}

	return nil, fmt.Errorf("%s not found", tsName)
}

// prewarmPriceCache предварительно прогревает кэш цен для ТС через интерфейс PriceCacheProvider
func (e *Executor) prewarmPriceCache(ctx context.Context, ts trading_system.TradingSystem, from, to time.Time) error {
	if from.IsZero() || to.IsZero() {
		return fmt.Errorf("dates from or to not set in config")
	}

	provider, ok := ts.(trading_system.PriceCacheProvider)
	if !ok {
		// ТС не поддерживает прогрев кэша
		return nil
	}

	// Получаем тикеры от ТС
	tickers, err := provider.GetTickersForCache(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tickers for cache: %w", err)
	}

	if len(tickers) == 0 {
		log.Printf("No tickers found for prewarming %s", ts.Name())
		return nil
	}

	// Используем существующий пул или создаём новый
	if e.priceCache == nil {
		e.priceCache = cache.NewPool(ctx, e.priceCandleStore, from, to, store.Timeframe1m)
	}

	log.Printf("Prewarming price cache for %s with %d tickers", ts.Name(), len(tickers))

	// Ограничитель параллельности
	sem := make(chan struct{}, e.priceCacheWorkers)
	var wg sync.WaitGroup

	// Запускаем обработку для каждого тикера
	for _, ticker := range tickers {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			sem <- struct{}{}        // захватываем слот
			defer func() { <-sem }() // освобождаем слот

			// Используем FindRange для прогрева - это загрузит данные в кэш
			candles := e.priceCache.FindRange(t, e.priceCache.From(), e.priceCache.To())
			if candles != nil {
				log.Printf("  Prewarmed %s: %d candles", t, len(candles))
			} else {
				log.Printf("  WARNING: no candles for %s", t)
			}
		}(ticker)
	}

	wg.Wait()

	log.Printf("Price cache prewarming completed for %s", ts.Name())

	// Устанавливаем кэш в ТС
	if tsWithCache, ok := ts.(interface{ SetPriceCache(*cache.PriceCachePool) }); ok {
		tsWithCache.SetPriceCache(e.priceCache)
	}

	// Также устанавливаем кэш склеенных цен если есть
	if e.gluedPriceCache != nil {
		if tsWithGluedCache, ok := ts.(interface {
			SetGluedPriceCache(*cache.GluedPriceCachePool)
		}); ok {
			tsWithGluedCache.SetGluedPriceCache(e.gluedPriceCache)
		}
	}

	return nil
}

// prewarmGluedPriceCache прогревает кэш склеенных цен для фьючерсов
func (e *Executor) prewarmGluedPriceCache(ctx context.Context, config *ScenarioConfig, from, to time.Time) error {
	if from.IsZero() || to.IsZero() {
		return fmt.Errorf("dates not found in config for glued price cache")
	}

	// Собираем уникальные instrument_types из всех FuturesUniversalClassicTS сценариев
	instrumentTypes := make(map[string]struct{})

	for _, scenario := range config.GetEnabledScenarios() {
		ts, err := e.getTSByName(scenario.TradingSystem)
		if err != nil {
			continue
		}

		// Проверяем, поддерживает ли ТС интерфейс GluedPriceCacheProvider
		provider, ok := ts.(trading_system.GluedPriceCacheProvider)
		if !ok {
			continue
		}

		instrumentType := provider.GetInstrumentType()
		if instrumentType != "" {
			instrumentTypes[instrumentType] = struct{}{}
		}

		instrumentTypes["Si"] = struct{}{}
		instrumentTypes["SBRF"] = struct{}{}
		instrumentTypes["GAZR"] = struct{}{}
		instrumentTypes["Gold"] = struct{}{}
		instrumentTypes["SILV"] = struct{}{}
	}

	if len(instrumentTypes) == 0 {
		log.Printf("No futures instrument types found for prewarming glued price cache")
		return nil
	}

	// Создаём GluedPriceCachePool если ещё не создан
	if e.gluedPriceCache == nil {
		// Получаем даты из первого сценария с FuturesUniversalClassicTS
		e.gluedPriceCache = cache.NewGluedPriceCachePool(
			ctx,
			e.priceCandleStore,
			e.securitiesStore,
			gluer.New(),
			from,
			to,
		)
	}

	// Прогреваем кэш для всех instrument_types
	types := make([]string, 0, len(instrumentTypes))
	for t := range instrumentTypes {
		types = append(types, t)
	}

	log.Printf("Prewarming glued price cache for %d instrument types: %v", len(types), types)

	if err := e.gluedPriceCache.Prewarm(ctx, types); err != nil {
		return fmt.Errorf("failed to prewarm glued price cache: %w", err)
	}

	log.Printf("Glued price cache prewarming completed")

	// Устанавливаем кэш во все FuturesUniversalClassicTS
	for _, scenario := range config.GetEnabledScenarios() {
		ts, err := e.getTSByName(scenario.TradingSystem)
		if err != nil {
			continue
		}

		if tsWithGluedCache, ok := ts.(interface {
			SetGluedPriceCache(*cache.GluedPriceCachePool)
		}); ok {
			tsWithGluedCache.SetGluedPriceCache(e.gluedPriceCache)
		}
	}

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
func (e *Executor) generateBatchReport(tsName trading_system.TradingSystemName, results []ResultItem) error {
	batchConfig := &report.GeneralBatchReportConfig{
		Batches: make([]report.GeneralBatchReportItem, 0, len(results)),
	}

	for _, r := range results {
		batchConfig.Batches = append(batchConfig.Batches, report.GeneralBatchReportItem{
			Context:  r.MetricsContext,
			Data:     r.GeneralReport,
			Code:     r.Code,
			DealList: r.DealList,
		})
	}

	err := e.reportGen.GenerateV2(context.Background(), string(tsName), &report.GeneratorConfig{
		GeneralBatchReportConfig: batchConfig,
		Datetime:                 time.Now(),
	})
	if err != nil {
		return fmt.Errorf("generate batch report: %w", err)
	}

	// Запись в файл - нужно добавить
	log.Printf("Batch report generated with %d combinations", len(results))
	return nil
}
