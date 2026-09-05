package trading_system

//go:generate mockgen -destination=mocks/ts_executor_mock.go -package=mocks -source=$GOFILE

import (
	"context"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// calculateProfitRel вычисляет относительную прибыль в процентах
func calculateProfitRel(dealList []*deals.Deal, startCapital float64) float64 {
	if len(dealList) == 0 || startCapital <= 0 {
		return 0
	}

	var totalProfit float64
	for _, d := range dealList {
		totalProfit += d.Profit
	}

	return (totalProfit / startCapital) * 100
}

// ExecutionResult результат выполнения TradingSystemExecutor
type ExecutionResult struct {
	Execution *store.TradingSystemExecution
	Deals     []*deals.Deal
	IsSkipped bool
}

// TSExecutorInterface интерфейс для TradingSystemExecutor
type TSExecutorInterface interface {
	Execute(ctx context.Context, tradingSystem TradingSystem) (*ExecutionResult, error)
}

// TradingSystemExecutor выполняет TS с управлением прогонами
type TradingSystemExecutor struct {
	execStore    *store.ExecutionStore
	dealStore    store.DealStoreInterface
	reportStore  store.ReportStoreInterface
	reportGen    *report.ReportGenerator
	priceCache   *cache.PriceCachePool
	tradingDates store.TradingDateStoreInterface
}

// NewTradingSystemExecutor создаёт executor без TS (TS нужно установить через WithTradingSystem)
func NewTradingSystemExecutor(
	execStore *store.ExecutionStore,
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

// Execute выполняет TS с управлением прогонами
func (e *TradingSystemExecutor) Execute(ctx context.Context, tradingSystem TradingSystem) (*ExecutionResult, error) {
	config := tradingSystem.GetConfig()

	// Извлекаем idempotencyKey из конфига
	idempotencyKey, params, err := getIdempotencyKey(config)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get idempotency key from config")
	}

	// Определяем режим сохранения
	shouldSaveExecution := tradingSystem.ShouldSaveExecution()
	shouldSaveDeals := tradingSystem.ShouldSaveDeals()

	// Если есть idempotencyKey - проверяем прогон
	if shouldSaveExecution && idempotencyKey != "" {
		exec, err := e.execStore.GetExecutionByIdempotencyKey(ctx, string(tradingSystem.Name()), idempotencyKey)
		if err != nil {
			return nil, errors.Wrap(err, "failed to check existing execution")
		}
		if exec != nil {
			// Возвращаем существующий результат без повторного выполнения
			return &ExecutionResult{
				Execution: exec,
				IsSkipped: true,
			}, nil
		}
	}

	// Извлекаем даты и капитал из конфига
	from, to := getConfigDates(config)
	startCapital := getStartCapital(config)

	// Выполняем TS (tickers берутся из конфига)
	dealList, realIdempotencyKey, err := tradingSystem.Execute(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute trading system")
	}

	if !shouldSaveExecution || idempotencyKey == "" {
		if idempotencyKey == "" {
			log.Printf("empty idempotency key")
		}

		// Не сохраняем ничего в БД
		return &ExecutionResult{
			Execution: nil,
			Deals:     dealList,
			IsSkipped: false,
		}, nil
	}

	// Начинаем транзакцию для атомарного сохранения
	tx, err := e.execStore.BeginTx(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}

	// Добавляем tx в контекст для всех последующих операций
	txCtx := store.WithTx(ctx, tx)

	// Вычисляем статистику до создания прогона
	totalDeals := len(dealList)
	profitRel := calculateProfitRel(dealList, startCapital)

	if realIdempotencyKey != idempotencyKey {
		//if rbErr := tx.Rollback(); rbErr != nil {
		//	log.Printf("failed to rollback: %v", rbErr)
		//}
		//return nil, fmt.Errorf("base key %s not equal to real key %s", idempotencyKey, realIdempotencyKey)
	}

	// Создаём прогон в БД со статистикой
	exec, err := e.createExecution(txCtx, tradingSystem.Name(), idempotencyKey, params, from, to, totalDeals, profitRel)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			log.Printf("failed to rollback: %v", rbErr)
		}
		return nil, errors.Wrapf(err, "failed to create execution with idempotencyKey %s", idempotencyKey)
	}

	// Сохраняем сделки
	if shouldSaveDeals && len(dealList) > 0 {
		err = e.saveDeals(txCtx, exec.ID, dealList)
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				log.Printf("failed to rollback: %v", rbErr)
			}
			return nil, errors.Wrap(err, "failed to save deals")
		}
	}

	// Генерируем и сохраняем отчёт в БД
	if err := e.generateAndSaveReport(txCtx, tradingSystem.Name(), dealList, exec, startCapital, from, to); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			log.Printf("failed to rollback: %v", rbErr)
		}
		return nil, errors.Wrap(err, "failed to generate and save report")
	}

	// Коммитим транзакцию
	if err := tx.Commit(); err != nil {
		return nil, errors.Wrap(err, "failed to commit transaction")
	}

	return &ExecutionResult{
		Execution: exec,
		Deals:     dealList,
		IsSkipped: false,
	}, nil
}

// createExecution создаёт прогон в БД
func (e *TradingSystemExecutor) createExecution(ctx context.Context, tsName TradingSystemName, idempotencyKey string, params map[string]interface{}, from, to time.Time, totalDeals int, profitRel float64) (*store.TradingSystemExecution, error) {
	exec := &store.TradingSystemExecution{
		TSName:         string(tsName),
		IdempotencyKey: idempotencyKey,
		FromDate:       from,
		ToDate:         to,
		TotalDeals:     totalDeals,
		ProfitRel:      profitRel,
		Parameters:     params,
	}
	return e.execStore.CreateExecution(ctx, exec)
}

// saveDeals сохраняет сделки в БД
func (e *TradingSystemExecutor) saveDeals(ctx context.Context, executionID string, dealList []*deals.Deal) error {
	// Устанавливаем ExecutionID для каждой сделки
	for _, d := range dealList {
		d.ExecutionID = executionID
	}
	return e.dealStore.SaveDeals(ctx, dealList)
}

// generateAndSaveReport генерирует и сохраняет отчёт
func (e *TradingSystemExecutor) generateAndSaveReport(ctx context.Context, tsName TradingSystemName, dealList []*deals.Deal, exec *store.TradingSystemExecution, startCapital float64, from, to time.Time) error {
	if exec == nil {
		return nil
	}

	tradingDates, err := e.tradingDates.GetTradingDatesFiltered(ctx, store.TradingDatesFilter{
		From: &from,
		To:   &to,
	})
	if err != nil {
		return errors.Wrap(err, "failed to get trading dates")
	}

	// Генерируем и сохраняем отчёт
	genConfig := &report.GeneratorConfig{
		Datetime:             time.Now(),
		StartCapital:         startCapital,
		From:                 from,
		To:                   to,
		RiskFreeRate:         0.15, // TODO: брать из конфига
		GeneralReportConfig:  &report.GeneralReportConfig{DealList: dealList},
		CapitalReportConfig:  &report.CapitalReportConfig{DealList: dealList},
		DealListReportConfig: &report.DealListReportConfig{DealList: dealList},
		TradingDates:         tradingDates.DatesList,
	}

	// Используем GenerateAndSave для генерации и сохранения
	return e.reportGen.GenerateAndSave(ctx, string(tsName), genConfig, exec.ID)
}

// getIdempotencyKey извлекает idempotencyKey из конфига
// Проверяет наличие метода GenerateKey() и вызывает его
func getIdempotencyKey(config interface{}) (string, map[string]interface{}, error) {
	if config == nil {
		return "", nil, nil
	}

	idempotencyKeyRetriever, ok := config.(IdempotencyKeyRetriever)
	if !ok {
		return "", nil, nil
	}

	key, params, err := idempotencyKeyRetriever.GenerateKey()
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to generate key")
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
