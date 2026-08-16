package multi_strategy

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// MultiStrategyTS объединяет сделки из нескольких прогонов (executionIDs).
// Для каждого executionID извлекает execution.Parameters, клонирует переданный
// FuturesSimpleTS, применяет параметры и выполняет.
type MultiStrategyTS struct {
	name            trading_system.TradingSystemName
	executionStore  *store.ExecutionStore
	dealStore       *store.DealStore
	dealFactory     deals.DealFactory
	futuresSimpleTS *trading_system.FuturesSimpleTS
	config          *MultiStrategyConfig
}

// NewMultiStrategyTS создаёт новый экземпляр MultiStrategyTS
func NewMultiStrategyTS(
	configPath string,
	executionStore *store.ExecutionStore,
	dealFactory deals.DealFactory,
	dealStore *store.DealStore,
	futureSimpleTS *trading_system.FuturesSimpleTS,
) (*MultiStrategyTS, error) {
	config, err := loadMultiStrategyConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load multi strategy config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid multi strategy config: %w", err)
	}

	return &MultiStrategyTS{
		name:            trading_system.MultiStrategySystemName,
		executionStore:  executionStore,
		dealFactory:     dealFactory,
		dealStore:       dealStore,
		futuresSimpleTS: futureSimpleTS,
		config:          config,
	}, nil
}

func (m *MultiStrategyTS) Name() trading_system.TradingSystemName {
	return m.name
}

// Execute для каждого executionID загружает execution, извлекает Parameters,
// клонирует FuturesSimpleTS, применяет параметры, выполняет.
func (m *MultiStrategyTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	executionIDs := m.config.ExecutionIDs

	var allDeals []*deals.Deal

	for _, execID := range executionIDs {
		fmt.Printf("Обрабатываю execution: %s\n", execID)

		// 1. Загружаем execution
		execution, err := m.executionStore.GetExecutionByID(ctx, execID)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get execution %s: %w", execID, err)
		}
		if execution == nil {
			fmt.Printf("  execution %s не найден, пропускаю\n", execID)
			continue
		}

		fmt.Printf("  TS: %s, даты: %s - %s\n", execution.TSName,
			execution.FromDate.Format("2006-01-02"),
			execution.ToDate.Format("2006-01-02"))

		// 2. Клонируем FuturesSimpleTS (вместе с конфигом)
		clonedTS := m.futuresSimpleTS.Clone()

		// 3. Получаем клонированный конфиг и настраиваем
		cfg := clonedTS.GetConfig().(*trading_system.FuturesSimpleConfig)

		tmpParams := execution.Parameters
		tmpParams["date_from"] = execution.FromDate.Format(time.DateOnly)
		tmpParams["date_to"] = execution.ToDate.Format(time.DateOnly)
		// 4. Применяем параметры из execution.Parameters
		applyParameters(cfg, execution.Parameters)

		// 5. Переопределяем флаги
		cfg.EnableSavingExecution = false
		cfg.EnableSavingDeals = true

		clonedTS.ApplyConfig(cfg)

		// 6. Выполняем ТС
		deals, _, err := clonedTS.Execute(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("failed to execute FuturesSimpleTS for exec %s: %w", execID, err)
		}

		fmt.Printf("  Получено сделок: %d\n", len(deals))
		allDeals = append(allDeals, deals...)
	}

	if len(allDeals) == 0 {
		return nil, "", fmt.Errorf("no deals produced for specified execution IDs: %v", executionIDs)
	}

	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	m.dealFactory.Reset()
	m.dealFactory.WithAbsoluteCommission(*m.config.AbsoluteCommission)

	capitalPerPosition := m.config.StartCapital
	var newDeals []*deals.Deal
	for i, deal := range allDeals {
		size := int64(capitalPerPosition / (deal.InPrice / 0.001))
		if size != deal.Size {
			//println(fmt.Sprintf("different size on %s deal", deal.InDate.Format(time.DateOnly)))
		}

		// make deal
		// Создаем сделку
		// Convert MFE/MAE to total (for all contracts)
		newDeal, err := m.dealFactory.
			WithInPrice(deal.InPrices).
			WithOutPrice(deal.OutPrices).
			WithSize(size).
			WithPositionPrices(deal.History).
			WithMAEMFE(deal.MFE, deal.MFEDate, deal.MFE, deal.MFEDate).
			WithSecurity(&store.Security{
				Supertype: "Фьючерсы",
				PriceStep: lo.ToPtr(float64(0.001)),
			}).
			MakeDeal(deal.Ticker, deal.Type)
		if err != nil {
			return nil, "", errors.Wrapf(err, "can't recalculate deal %d", i)
		}

		capitalPerPosition += deal.Profit

		newDeals = append(newDeals, newDeal)
	}
	return newDeals, "", nil
}

func (m *MultiStrategyTS) Clone() trading_system.TradingSystem {
	dealFactory := m.dealFactory.Clone().Reset()
	//config := m.config.Clone()
	return &MultiStrategyTS{
		name:           m.name,
		executionStore: m.executionStore,
		dealStore:      m.dealStore,
		dealFactory:    dealFactory,
		config:         m.config,
	}
}

// ApplyConfig применяет конфиг к существующей ТС
func (m *MultiStrategyTS) ApplyConfig(config interface{}) error {
	multiStrategyConfig, ok := config.(*MultiStrategyConfig)
	if !ok {
		return fmt.Errorf("invalid config type: expected *FuturesSimpleConfig, got %T", config)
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

// applyParameters применяет map параметров к FuturesSimpleConfig
func applyParameters(cfg *trading_system.FuturesSimpleConfig, params map[string]interface{}) {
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
