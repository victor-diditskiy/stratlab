package trading_system

import (
	"context"
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// PublicationDependencies нужны прямым legacy entry points для того же пути,
// которым управляет TradingSystemExecutor.
type PublicationDependencies struct {
	TradingDates store.TradingDateStoreInterface
	Generator    *report.ReportGenerator
	WriteCSV     bool
}

type executionTradingSystem interface {
	Execute(context.Context) ([]*store.Deal, string, error)
	Name() TradingSystemName
	GetConfig() interface{}
	ShouldSaveExecution() bool
	ShouldSaveDeals() bool
}

func executeDirect(ctx context.Context, ts executionTradingSystem, executions *store.ExecutionStore, dealStore *store.DealStore, deps PublicationDependencies) ([]*store.Deal, string, error) {
	if ts.ShouldSaveExecution() && (executions == nil || deps.Generator == nil || deps.TradingDates == nil || (ts.ShouldSaveDeals() && dealStore == nil)) {
		return nil, "", fmt.Errorf("direct execution publication dependencies are required")
	}
	if deps.WriteCSV && (deps.Generator == nil || deps.TradingDates == nil) {
		return nil, "", fmt.Errorf("CSV metric context dependencies are required")
	}
	executor := NewTradingSystemExecutor(executions, dealStore, nil, deps.Generator, deps.TradingDates)
	executor.writeCSV = deps.WriteCSV
	result, err := executor.execute(ctx, ts)
	if err != nil {
		return nil, "", err
	}
	if result.IsSkipped && result.Execution != nil && ts.ShouldSaveDeals() {
		facts, err := dealStore.FindBy(ctx, store.DealFilter{ExecutionID: result.Execution.ID})
		if err != nil {
			return nil, "", err
		}
		return facts, result.IdempotencyKey, nil
	}
	if deps.WriteCSV && !result.IsSkipped && result.ReportConfig != nil {
		if err := deps.Generator.GenerateV2(ctx, string(ts.Name()), result.ReportConfig); err != nil {
			return nil, "", err
		}
	}
	return result.Deals, result.IdempotencyKey, nil
}

// simpleInvocation адаптирует прежнюю сигнатуру SimpleTS.Execute к общему executor.
type simpleInvocation struct{ *SimpleTS }

func (s simpleInvocation) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	facts, err := s.SimpleTS.Execute(ctx)
	return facts, "", err
}

// divFarmingV2Invocation сохраняет прежний публичный тип результата V2.
type divFarmingV2Invocation struct{ *DivFarmingV2TS }

func (s divFarmingV2Invocation) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	facts, err := s.DivFarmingV2TS.Execute(ctx)
	return facts, "", err
}
