package multi_strategy

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// MultiStrategyTS объединяет сделки из нескольких прогонов (executionIDs).
// Использует сохранённые сделки; при их отсутствии повторяет FuturesUniversalClassicTS.
type MultiStrategyTS struct {
	name                      trading_system.TradingSystemName
	executionStore            executionReader
	dealStore                 dealReader
	dealFactory               deals.DealFactory
	futuresUniversalClassicTS trading_system.TradingSystem
	config                    *MultiStrategyConfig
}

type executionReader interface {
	GetExecutionByID(context.Context, string) (*store.TradingSystemExecution, error)
}

type dealReader interface {
	FindBy(context.Context, store.DealFilter) ([]*store.Deal, error)
}

type executionSnapshotContextKey struct{}

type executionSnapshot struct {
	owner      *MultiStrategyTS
	executions []*store.TradingSystemExecution
}

func inputExecutionSnapshot(ctx context.Context) ([]*store.TradingSystemExecution, bool) {
	snapshot, ok := ctx.Value(executionSnapshotContextKey{}).(*executionSnapshot)
	if !ok || snapshot == nil {
		return nil, false
	}
	return snapshot.executions, true
}

// PrepareExecution resolves and retains every configured source before callers
// perform result-cache lookups or start nested executions.
func (m *MultiStrategyTS) PrepareExecution(ctx context.Context) (context.Context, []*store.TradingSystemExecution, error) {
	if m.config == nil || len(m.config.ExecutionIDs) == 0 {
		return nil, nil, fmt.Errorf("execution_ids must not be empty")
	}
	if m.executionStore == nil {
		return nil, nil, fmt.Errorf("execution store is required for MultiStrategy preflight")
	}
	snapshots := make([]*store.TradingSystemExecution, 0, len(m.config.ExecutionIDs))
	byID := make(map[string]*store.TradingSystemExecution, len(m.config.ExecutionIDs))
	for _, id := range m.config.ExecutionIDs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		execution, exists := byID[id]
		if !exists {
			var err error
			execution, err = m.executionStore.GetExecutionByID(ctx, id)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to preflight execution %s: %w", id, err)
			}
			if execution == nil {
				return nil, nil, fmt.Errorf("configured execution %s was not found", id)
			}
			if execution.ID != id {
				return nil, nil, fmt.Errorf("preflight execution %s returned mismatched ID %s", id, execution.ID)
			}
			encoded, err := json.Marshal(execution)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to snapshot execution %s: %w", id, err)
			}
			var copy store.TradingSystemExecution
			if err := json.Unmarshal(encoded, &copy); err != nil {
				return nil, nil, fmt.Errorf("failed to decode execution snapshot %s: %w", id, err)
			}
			execution = &copy
			byID[id] = execution
		}
		snapshots = append(snapshots, execution)
	}
	return context.WithValue(ctx, executionSnapshotContextKey{}, &executionSnapshot{owner: m, executions: snapshots}), snapshots, nil
}

// NewMultiStrategyTS создаёт новый экземпляр MultiStrategyTS
func NewMultiStrategyTS(
	configPath string,
	executionStore *store.ExecutionStore,
	dealFactory deals.DealFactory,
	dealStore *store.DealStore,
	futuresUniversalClassicTS *universal_classic.FuturesUniversalClassicTS,
) (*MultiStrategyTS, error) {
	config, err := loadMultiStrategyConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load multi strategy config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid multi strategy config: %w", err)
	}

	return &MultiStrategyTS{
		name:                      trading_system.MultiStrategySystemName,
		executionStore:            executionStore,
		dealFactory:               dealFactory,
		dealStore:                 dealStore,
		futuresUniversalClassicTS: futuresUniversalClassicTS,
		config:                    config,
	}, nil
}

func (m *MultiStrategyTS) Name() trading_system.TradingSystemName {
	return m.name
}

// Execute для каждого executionID загружает execution, извлекает Parameters,
// клонирует FuturesUniversalClassicTS, применяет параметры, выполняет.
func (m *MultiStrategyTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	if m.config == nil {
		return nil, "", fmt.Errorf("multi strategy config is nil")
	}
	executionIDs := m.config.ExecutionIDs
	snapshots, ok := inputExecutionSnapshot(ctx)
	if snapshot, exists := ctx.Value(executionSnapshotContextKey{}).(*executionSnapshot); exists && snapshot != nil && snapshot.owner != m {
		ok = false
	}
	if !ok {
		var err error
		ctx, snapshots, err = m.PrepareExecution(ctx)
		if err != nil {
			return nil, "", err
		}
	}
	if len(snapshots) != len(executionIDs) {
		return nil, "", fmt.Errorf("preflight snapshot does not match configured execution IDs")
	}
	// Проверяем весь набор до первого вложенного Execute.
	for i, execution := range snapshots {
		if execution == nil || execution.ID != executionIDs[i] {
			return nil, "", fmt.Errorf("preflight snapshot does not match execution ID %s", executionIDs[i])
		}
	}

	var allDeals []*deals.Deal
	savedDeals := make(map[*store.Deal]bool)

	for i, execution := range snapshots {
		execID := executionIDs[i]
		fmt.Printf("Обрабатываю execution: %s\n", execID)

		fmt.Printf("  TS: %s, даты: %s - %s\n", execution.TSName,
			execution.FromDate.Format("2006-01-02"),
			execution.ToDate.Format("2006-01-02"))

		if m.dealStore != nil {
			stored, err := m.dealStore.FindBy(ctx, store.DealFilter{ExecutionID: execID})
			if err != nil {
				return nil, "", fmt.Errorf("failed to read deals for execution %s: %w", execID, err)
			}
			if len(stored) > 0 {
				for _, deal := range stored {
					if deal == nil || deal.Size <= 0 || deal.ExecutionID != execID {
						return nil, "", fmt.Errorf("invalid saved deal for execution %s", execID)
					}
					savedDeals[deal] = true
				}
				allDeals = append(allDeals, stored...)
				fmt.Printf("  Использованы сохранённые сделки: %d\n", len(stored))
				continue
			}
		}

		// 2. Клонируем FuturesUniversalClassicTS (вместе с конфигом)
		if m.futuresUniversalClassicTS == nil {
			return nil, "", fmt.Errorf("nested trading system prototype is required")
		}
		clonedTS := m.futuresUniversalClassicTS.Clone()
		if clonedTS == nil {
			return nil, "", fmt.Errorf("nested trading system clone is nil")
		}

		// 3. Получаем клонированный конфиг и настраиваем
		cfg, ok := clonedTS.GetConfig().(*trading_system.FuturesUniversalClassicConfig)
		if !ok || cfg == nil {
			return nil, "", fmt.Errorf("nested trading system config must be FuturesUniversalClassicConfig")
		}

		// 4. Применяем параметры из execution.Parameters
		params := make(map[string]interface{}, len(execution.Parameters)+2)
		for key, value := range execution.Parameters {
			params[key] = value
		}
		params["date_from"] = execution.FromDate.Format(time.DateOnly)
		params["date_to"] = execution.ToDate.Format(time.DateOnly)
		applyParameters(cfg, params)

		// 5. Переопределяем флаги
		cfg.EnableSavingExecution = false
		cfg.EnableSavingDeals = true

		if err := clonedTS.ApplyConfig(cfg); err != nil {
			return nil, "", fmt.Errorf("failed to apply source execution %s config: %w", execID, err)
		}

		// 6. Выполняем ТС
		deals, _, err := clonedTS.Execute(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("failed to execute FuturesUniversalClassicTS for exec %s: %w", execID, err)
		}

		fmt.Printf("  Получено сделок: %d\n", len(deals))
		allDeals = append(allDeals, deals...)
	}

	if len(allDeals) == 0 {
		return []*deals.Deal{}, "", nil
	}

	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	m.dealFactory.Reset()
	m.dealFactory.WithAbsoluteCommission(*m.config.AbsoluteCommission)

	capitalPerPosition := m.config.StartCapital
	var newDeals []*deals.Deal
	for i, deal := range allDeals {
		positionBudget := capitalPerPosition * m.config.AllocationPerPosition / float64(len(executionIDs))
		size := int64(positionBudget / (deal.InPrice / 0.001))
		entry, exit := deal.InPrices, deal.OutPrices
		if savedDeals[deal] {
			// В БД сохранены факты исполнения, но не массивы свечей.
			entry = []*store.PriceCandle{{Ticker: deal.Ticker, Datetime: deal.InDate, Close: deal.InPrice}}
			exit = []*store.PriceCandle{{Ticker: deal.Ticker, Datetime: deal.OutDate, Close: deal.OutPrice}}
		}

		// make deal
		// Создаем сделку
		// Convert MFE/MAE to total (for all contracts)
		newDeal, err := m.dealFactory.
			WithInPrice(entry).
			WithOutPrice(exit).
			WithSize(size).
			WithPositionPrices(deal.History).
			WithMAEMFE(deal.MFE, deal.MFEDate, deal.MFE, deal.MFEDate).
			WithSecurity(&store.Security{
				Supertype: "Фьючерсы",
				PriceStep: lo.ToPtr(float64(0.001)),
			}).
			MakeDeal(deal.Ticker, deal.DealTypeValue())
		if err != nil {
			return nil, "", errors.Wrapf(err, "can't recalculate deal %d", i)
		}
		if savedDeals[deal] {
			// Сохраняем факты, для которых у загруженной сделки нет ценовой истории.
			ratio := float64(size) / float64(deal.Size)
			newDeal.Metadata = append(json.RawMessage(nil), deal.Metadata...)
			newDeal.MFE, newDeal.MAE = deal.MFE*ratio, deal.MAE*ratio
			newDeal.MFESingle, newDeal.MAESingle = deal.MFESingle, deal.MAESingle
			newDeal.MFERel, newDeal.MAERel = deal.MFERel, deal.MAERel
			newDeal.MFEDate, newDeal.MAEDate = deal.MFEDate, deal.MAEDate
			newDeal.DailyMFE = append([]float64(nil), deal.DailyMFE...)
			newDeal.DailyMAE = append([]float64(nil), deal.DailyMAE...)
			newDeal.Slippage, newDeal.SlippageIn, newDeal.SlippageOut = deal.Slippage*ratio, deal.SlippageIn*ratio, deal.SlippageOut*ratio
			newDeal.SlippageRel, newDeal.SlippageInRel, newDeal.SlippageOutRel = deal.SlippageRel, deal.SlippageInRel, deal.SlippageOutRel
			newDeal.Profit -= newDeal.Slippage
			newDeal.ProfitSingle -= newDeal.Slippage / float64(size)
			newDeal.ProfitRel = newDeal.Profit / (deal.InPrice / 0.001 * float64(size))
		}

		capitalPerPosition += deal.Profit

		newDeals = append(newDeals, newDeal)
	}
	return newDeals, "", nil
}

func (m *MultiStrategyTS) Clone() trading_system.TradingSystem {
	dealFactory := m.dealFactory.Clone().Reset()
	var config *MultiStrategyConfig
	if m.config != nil {
		copy := *m.config
		copy.ExecutionIDs = append([]string(nil), m.config.ExecutionIDs...)
		if copy.RiskFreeRate != nil {
			value := *copy.RiskFreeRate
			copy.RiskFreeRate = &value
		}
		if copy.AbsoluteCommission != nil {
			value := *copy.AbsoluteCommission
			copy.AbsoluteCommission = &value
		}
		if copy.DateFrom != nil {
			value := *copy.DateFrom
			copy.DateFrom = &value
		}
		if copy.DateTo != nil {
			value := *copy.DateTo
			copy.DateTo = &value
		}
		config = &copy
	}
	return &MultiStrategyTS{
		name:                      m.name,
		executionStore:            m.executionStore,
		dealStore:                 m.dealStore,
		dealFactory:               dealFactory,
		config:                    config,
		futuresUniversalClassicTS: m.futuresUniversalClassicTS,
	}
}

// ApplyConfig применяет конфиг к существующей ТС
func (m *MultiStrategyTS) ApplyConfig(config interface{}) error {
	multiStrategyConfig, ok := config.(*MultiStrategyConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesUniversalClassicConfig, got %T", config)
	}
	m.config = multiStrategyConfig
	return nil
}

// GetConfig возвращает текущий конфиг ТС
func (m *MultiStrategyTS) GetConfig() interface{} {
	return m.config
}

// LoadConfig загружает конфиг из файла и возвращает его
func (m *MultiStrategyTS) LoadConfig(path string) (interface{}, error) {
	return m.config, nil
}

// ShouldSaveDeals возвращает true, если нужно сохранять сделки в БД
func (m *MultiStrategyTS) ShouldSaveDeals() bool {
	return true
}

// ShouldSaveExecution возвращает true, если нужно сохранять execution в БД
func (m *MultiStrategyTS) ShouldSaveExecution() bool {
	return true
}

// applyParameters применяет map параметров к FuturesUniversalClassicConfig
func applyParameters(cfg *trading_system.FuturesUniversalClassicConfig, params map[string]interface{}) {
	if len(params) == 0 {
		return
	}

	for key, value := range params {
		switch key {
		case "version":
			if v, ok := value.(string); ok {
				cfg.Version = v
			}
		case "instrument_type":
			if v, ok := value.(string); ok {
				cfg.InstrumentType = v
			}
		case "start_capital":
			if v, ok := toFloat64(value); ok {
				cfg.StartCapital = v
			}
		case "absolute_commission":
			if v, ok := toFloat64(value); ok {
				cfg.AbsoluteCommission = v
			}
		case "allocation_per_position":
			if v, ok := toFloat64(value); ok {
				cfg.AllocationPerPosition = v
			}
		case "date_from":
			if v, ok := toTime(value); ok {
				cfg.DateFrom = &v
			}
		case "date_to":
			if v, ok := toTime(value); ok {
				cfg.DateTo = &v
			}
		case "start_window_time":
			if v, ok := toInt(value); ok {
				cfg.StartWindowTime = v
			}
		case "end_window_time":
			if v, ok := toInt(value); ok {
				cfg.EndWindowTime = v
			}
		case "open_deal_time":
			if v, ok := toInt(value); ok {
				cfg.OpenDealTime = v
			}
		case "close_deal_time":
			if v, ok := toInt(value); ok {
				cfg.CloseDealTime = v
			}
		case "long_threshold":
			if v, ok := toFloat64(value); ok {
				cfg.LongThreshold = v
			}
		case "short_threshold":
			if v, ok := toFloat64(value); ok {
				cfg.ShortThreshold = v
			}
		case "threshold_alive_period":
			if v, ok := toInt(value); ok {
				cfg.ThresholdAlivePeriod = v
			}
		case "close_before_weekend":
			if v, ok := value.(bool); ok {
				cfg.CloseBeforeWeekend = v
			}
		case "take_profit":
			if v, ok := toFloat64(value); ok {
				cfg.TakeProfit = &v
			}
		case "stop_loss":
			if v, ok := toFloat64(value); ok {
				cfg.StopLoss = &v
			}
		}
	}
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case string:
		var result float64
		if _, err := fmt.Sscanf(val, "%f", &result); err == nil {
			return result, true
		}
	}
	return 0, false
}

func toInt(v interface{}) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case float64:
		return int(val), true
	case string:
		var result int
		if _, err := fmt.Sscanf(val, "%d", &result); err == nil {
			return result, true
		}
	}
	return 0, false
}

func toTime(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case time.Time:
		return val, true
	case string:
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05Z",
			"2006-01-02",
		}
		for _, f := range formats {
			if t, err := time.Parse(f, val); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}
