package trading_system

//go:generate mockgen -destination=mocks/ts_executor_mock.go -package=mocks -source=$GOFILE

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/statistic"
)

// ExecutionResult результат выполнения TradingSystemExecutor
type ExecutionResult struct {
	ReportConfig   *report.GeneratorConfig
	IdempotencyKey string
	Execution      *store.TradingSystemExecution
	Deals          []*deals.Deal
	IsSkipped      bool
}

// TSExecutorInterface интерфейс для TradingSystemExecutor
type TSExecutorInterface interface {
	Execute(ctx context.Context, tradingSystem TradingSystem) (*ExecutionResult, error)
}

// executionIdentityStore — минимальная граница persistence для executor.
type executionIdentityStore interface {
	BeginTx(context.Context) (*sql.Tx, error)
	GetExecutionByIdentity(context.Context, string, string, string) (*store.TradingSystemExecution, error)
	CreateExecutionWithIdentity(context.Context, *store.TradingSystemExecution) (*store.TradingSystemExecution, bool, error)
}

// TradingSystemExecutor выполняет TS с управлением прогонами
type TradingSystemExecutor struct {
	writeCSV     bool
	execStore    executionIdentityStore
	dealStore    store.DealStoreInterface
	reportStore  store.ReportStoreInterface
	reportGen    *report.ReportGenerator
	priceCache   *cache.PriceCachePool
	tradingDates store.TradingDateStoreInterface
}

// NewTradingSystemExecutor создаёт executor без TS (TS нужно установить через WithTradingSystem)
func NewTradingSystemExecutor(
	execStore executionIdentityStore,
	dealStore store.DealStoreInterface,
	reportStore store.ReportStoreInterface,
	reportGen *report.ReportGenerator,
	tradingDates store.TradingDateStoreInterface,
) *TradingSystemExecutor {
	return &TradingSystemExecutor{
		execStore:    execStore,
		dealStore:    dealStore,
		reportStore:  reportStore,
		reportGen:    reportGen,
		tradingDates: tradingDates,
	}
}

// WithReportOutput включает snapshot/context и для прогона без persistence.
// CSV записывает caller после успешного исполнения/публикации.
func (e *TradingSystemExecutor) WithReportOutput() *TradingSystemExecutor {
	copy := *e
	copy.writeCSV = true
	return &copy
}

// Execute выполняет TS с управлением прогонами
func (e *TradingSystemExecutor) Execute(ctx context.Context, tradingSystem TradingSystem) (*ExecutionResult, error) {
	return e.execute(ctx, tradingSystem)
}

func (e *TradingSystemExecutor) execute(ctx context.Context, tradingSystem executionTradingSystem) (*ExecutionResult, error) {
	config := tradingSystem.GetConfig()

	// Извлекаем idempotencyKey из конфига
	idempotencyKey, params, err := getIdempotencyKey(config)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get idempotency key from config")
	}
	var metricContext store.MetricsContext
	if source, ok := config.(MetricsConfigSource); ok {
		adapted, err := AdaptMetricsConfig(source)
		if err != nil {
			return nil, errors.Wrap(err, "invalid report metrics config")
		}
		metricContext = adapted
	} else if _, supported := config.(IdempotencyKeyRetriever); supported {
		return nil, fmt.Errorf("supported execution config %T does not expose report metrics context", config)
	}
	var inputExecutions []*store.TradingSystemExecution
	if preflight, ok := tradingSystem.(interface {
		PrepareExecution(context.Context) (context.Context, []*store.TradingSystemExecution, error)
	}); ok {
		ctx, inputExecutions, err = preflight.PrepareExecution(ctx)
		if err != nil {
			return nil, errors.Wrap(err, "failed to preflight input executions")
		}
	}

	// Определяем режим сохранения
	shouldSaveExecution := tradingSystem.ShouldSaveExecution()
	shouldSaveDeals := tradingSystem.ShouldSaveDeals()
	fingerprint, err := ComputeResultFingerprint(config, params, metricContext, inputExecutions)
	if err != nil {
		return nil, err
	}

	// Повтор identity возвращает первый опубликованный snapshot календаря (ADR-002).
	if shouldSaveExecution && idempotencyKey != "" {
		if e.execStore == nil {
			return nil, fmt.Errorf("execution store is required for persisted results")
		}
		exec, err := e.execStore.GetExecutionByIdentity(ctx, string(tradingSystem.Name()), idempotencyKey, fingerprint)
		if err != nil {
			return nil, errors.Wrap(err, "failed to check existing execution")
		}
		if exec != nil {
			// Возвращаем существующий результат без повторного выполнения
			return &ExecutionResult{IdempotencyKey: idempotencyKey,
				Execution: exec,
				IsSkipped: true,
			}, nil
		}
	}

	var calendar *store.TradingDates
	if (shouldSaveExecution && idempotencyKey != "") || e.writeCSV {
		if e.tradingDates == nil {
			return nil, fmt.Errorf("trading date store is required for persisted report context")
		}
		calendar, err = e.tradingDates.GetTradingDates(ctx)
		if err != nil {
			return nil, errors.Wrap(err, "failed to resolve metric calendar")
		}
		if calendar == nil {
			return nil, fmt.Errorf("trading date store returned a nil calendar")
		}
		metricContext.Calendar = &store.MetricCalendar{Dates: append([]time.Time{}, calendar.DatesList...), Source: "trading_dates"}
	}

	ctx, extras := report.WithExecutionExtras(ctx)

	// Выполняем TS (tickers берутся из конфига)
	dealList, _, err := tradingSystem.Execute(report.WithManagedExecution(ctx))
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute trading system")
	}
	// Закрепляем исходный порядок результата до любых report-сортировок.
	// Копии защищают объекты стратегии от записи execution metadata.
	resultDeals := make([]*deals.Deal, len(dealList))
	for i, deal := range dealList {
		if deal == nil {
			return nil, fmt.Errorf("trading system returned a nil deal at index %d", i)
		}
		copy := *deal
		ordinal := i
		copy.ReportOrdinal = &ordinal
		resultDeals[i] = &copy
	}
	dealList = resultDeals
	if metricContext.Calendar != nil {
		first, last := *metricContext.From, *metricContext.To
		for _, deal := range dealList {
			if deal.InDate.Before(first) {
				first = deal.InDate
			}
			if deal.OutDate.After(last) {
				last = deal.OutDate
			}
		}
		days, err := statistic.CanonicalTradingDays(metricContext.Calendar.Dates, first, last)
		if err != nil {
			return nil, err
		}
		metricContext.Calendar.Dates = days
	}
	metricContext.FactsPersisted = shouldSaveExecution && idempotencyKey != "" && shouldSaveDeals
	metricContext.InputOrderPersisted = metricContext.FactsPersisted
	var genConfig *report.GeneratorConfig
	if metricContext.Calendar != nil {
		genConfig = &report.GeneratorConfig{
			StartCapital: *metricContext.StartCapital, From: *metricContext.From, To: *metricContext.To, RiskFreeRate: metricContext.RiskFreeRate,
			TradingDates: metricContext.Calendar.Dates, Datetime: time.Now(),
			GeneralReportConfig: &report.GeneralReportConfig{DealList: dealList}, CapitalReportConfig: &report.CapitalReportConfig{DealList: dealList},
			DivDispersionReportConfig: extras.Dividend,
			DealListReportConfig:      &report.DealListReportConfig{DealList: dealList},
		}
	}

	if !shouldSaveExecution || idempotencyKey == "" {
		if idempotencyKey == "" {
			log.Printf("empty idempotency key")
		}

		// Не сохраняем ничего в БД
		return &ExecutionResult{IdempotencyKey: idempotencyKey,
			Execution: nil, ReportConfig: genConfig,
			Deals:     dealList,
			IsSkipped: false,
		}, nil
	}

	candidate := &store.TradingSystemExecution{
		TSName: string(tradingSystem.Name()), IdempotencyKey: idempotencyKey, ResultFingerprint: fingerprint,
		Parameters: params, MetricsContext: &metricContext,
	}
	published, skipped, err := report.NewPublisher(e.execStore, e.dealStore, e.reportGen).Publish(ctx, candidate, dealList, shouldSaveDeals, extras.Dividend)
	if err != nil {
		return nil, err
	}
	if skipped {
		return &ExecutionResult{IdempotencyKey: idempotencyKey, Execution: published, IsSkipped: true}, nil
	}
	for _, deal := range dealList {
		deal.ExecutionID = published.ID
	}
	return &ExecutionResult{IdempotencyKey: idempotencyKey, Execution: published, Deals: dealList, ReportConfig: genConfig}, nil
}

// getIdempotencyKey извлекает idempotencyKey из конфига
// Проверяет наличие метода GenerateKey() и вызывает его
func getIdempotencyKey(config interface{}) (string, map[string]interface{}, error) {
	if config == nil {
		return "", nil, nil
	}

	idempotencyKeyRetriever, ok := config.(IdempotencyKeyRetriever)
	if !ok {
		if _, requiresKey := config.(MetricsConfigSource); requiresKey {
			return "", nil, fmt.Errorf("supported execution config %T does not implement GenerateKey", config)
		}
		return "", nil, nil
	}

	key, params, err := idempotencyKeyRetriever.GenerateKey()
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to generate key")
	}
	if source, ok := config.(MetricsConfigSource); ok {
		metricContext, err := AdaptMetricsConfig(source)
		if err != nil {
			return "", nil, errors.Wrap(err, "invalid report metrics config")
		}
		if params == nil {
			params = make(map[string]interface{}, 2)
		}
		params["risk_free_rate"] = *metricContext.RiskFreeRate
		params["metrics_contract_version"] = string(metricContext.Version)
	}

	return key, params, nil
}

// FindIdempotencyKeyField ищет поле с тегом yaml:"idempotency_key" через reflection
func FindIdempotencyKeyField(config interface{}) (string, error) {
	if config == nil {
		return "", nil
	}

	v := reflect.ValueOf(config)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return "", nil
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		if strings.Contains(yamlTag, "idempotency_key") {
			fieldValue := v.Field(i)
			if fieldValue.Kind() == reflect.String {
				return fieldValue.String(), nil
			}
		}
	}

	return "", nil
}

// getEnableSavingDeals извлекает флаг enable_saving_deals из конфига
func getEnableSavingDeals(config interface{}) bool {
	if config == nil {
		return false
	}

	v := reflect.ValueOf(config)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return false
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		if strings.Contains(yamlTag, "enable_saving_deals") {
			fieldValue := v.Field(i)
			if fieldValue.Kind() == reflect.Bool {
				return fieldValue.Bool()
			}
		}
	}

	return false
}

// getConfigDates извлекает даты из конфига
func getConfigDates(config interface{}) (time.Time, time.Time) {
	if config == nil {
		return time.Time{}, time.Time{}
	}

	v := reflect.ValueOf(config)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return time.Time{}, time.Time{}
	}

	t := v.Type()
	var from, to time.Time

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		fieldValue := v.Field(i)

		if strings.Contains(yamlTag, "date_from") {
			if fieldValue.Kind() == reflect.Struct {
				// time.Time
				from = fieldValue.Interface().(time.Time)
			} else if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
				// *time.Time
				from = fieldValue.Elem().Interface().(time.Time)
			}
		}

		if strings.Contains(yamlTag, "date_to") {
			if fieldValue.Kind() == reflect.Struct {
				to = fieldValue.Interface().(time.Time)
			} else if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
				to = fieldValue.Elem().Interface().(time.Time)
			}
		}
	}

	return from, to
}

// getStartCapital извлекает start_capital из конфига
func getStartCapital(config interface{}) float64 {
	if config == nil {
		return 0
	}

	v := reflect.ValueOf(config)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return 0
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		fieldValue := v.Field(i)

		if strings.Contains(yamlTag, "start_capital") {
			if fieldValue.Kind() == reflect.Float64 {
				return fieldValue.Float()
			}
			if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
				return fieldValue.Elem().Float()
			}
		}
	}

	return 0
}
