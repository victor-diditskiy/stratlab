package report

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// ExecutionPublisherStore разрешает арбитраж только по полной identity результата.
type ExecutionPublisherStore interface {
	BeginTx(context.Context) (*sql.Tx, error)
	GetExecutionByIdentity(context.Context, string, string, string) (*store.TradingSystemExecution, error)
	CreateExecutionWithIdentity(context.Context, *store.TradingSystemExecution) (*store.TradingSystemExecution, bool, error)
}

type Publisher struct {
	executions ExecutionPublisherStore
	deals      store.DealStoreInterface
	generator  *ReportGenerator
}

func NewPublisher(executions ExecutionPublisherStore, dealStore store.DealStoreInterface, generator *ReportGenerator) *Publisher {
	return &Publisher{executions: executions, deals: dealStore, generator: generator}
}

// Publish сначала рассчитывает полный результат, затем атомарно сохраняет его.
// Возвращаемый bool означает повтор уже опубликованной identity.
func (p *Publisher) Publish(ctx context.Context, execution *store.TradingSystemExecution, list []*deals.Deal, saveDeals bool, additional ...*DivDispersionReportConfig) (_ *store.TradingSystemExecution, _ bool, resultErr error) {
	if execution == nil || execution.MetricsContext == nil {
		return nil, false, fmt.Errorf("execution metric context is required")
	}
	if p.executions == nil || p.generator == nil || p.generator.reportStore == nil {
		return nil, false, fmt.Errorf("publication stores and generator are required")
	}
	if saveDeals && p.deals == nil {
		return nil, false, fmt.Errorf("deal store is required")
	}
	metricContext := *execution.MetricsContext
	if err := metricContext.Validate(); err != nil {
		return nil, false, err
	}
	if metricContext.Version != store.MetricsContractV1 {
		return nil, false, fmt.Errorf("unsupported metrics version %q", metricContext.Version)
	}
	if metricContext.Calendar == nil {
		return nil, false, fmt.Errorf("publication calendar is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	// Глубокая копия не даёт persistence менять facts/config вызывающей стратегии.
	raw, err := json.Marshal(execution)
	if err != nil {
		return nil, false, err
	}
	var candidate store.TradingSystemExecution
	if err = json.Unmarshal(raw, &candidate); err != nil {
		return nil, false, err
	}
	raw, err = json.Marshal(list)
	if err != nil {
		return nil, false, err
	}
	var facts []*deals.Deal
	if err = json.Unmarshal(raw, &facts); err != nil {
		return nil, false, err
	}
	for i, d := range facts {
		if d == nil {
			return nil, false, fmt.Errorf("nil deal at %d", i)
		}
		ordinal := i
		d.ReportOrdinal = &ordinal
	}
	candidate.MetricsContext.FactsPersisted = saveDeals
	candidate.MetricsContext.InputOrderPersisted = saveDeals
	calendar := candidate.MetricsContext.Calendar.Dates
	general, err := p.generator.generateGeneralReport(&GeneralReportConfig{
		DealList: facts, StartCapital: *metricContext.StartCapital, From: *metricContext.From, To: *metricContext.To,
		RiskFreeRate: metricContext.RiskFreeRate, TradingDates: calendar,
	})
	if err != nil {
		return nil, false, fmt.Errorf("calculate general report: %w", err)
	}
	capital, err := p.generator.generateCapitalReport(&CapitalReportConfig{
		DealList: facts, StartCapital: *metricContext.StartCapital, From: *metricContext.From, To: *metricContext.To, TradingDates: calendar,
	})
	if err != nil {
		return nil, false, fmt.Errorf("calculate capital report: %w", err)
	}
	var dividendReports []*store.DivDispersionReportData
	for _, config := range additional {
		if config == nil {
			continue
		}
		data, err := p.generator.GenerateDividendProfitDispersionReport(config)
		if err != nil {
			return nil, false, err
		}
		dividendReports = append(dividendReports, data)
	}
	candidate.ProfitRel = general.ProfitPercent
	candidate.TotalDeals = len(facts)
	candidate.FromDate = *metricContext.From
	candidate.ToDate = *metricContext.To
	candidate.MetricsContractVersion = metricContext.Version
	candidate.MetricsProvenance, err = calculatedProvenance(general)
	if err != nil {
		return nil, false, err
	}
	candidate.MetricsProvenance["execution.profit_rel"] = store.MetricProvenance{State: "canonical", Source: string(metricContext.Version)}
	candidate.MetricsProvenance["capital.capital_curve"] = store.MetricProvenance{State: "canonical", Source: string(metricContext.Version)}
	if saveDeals {
		candidate.MetricsProvenance["facts.deals"] = store.MetricProvenance{State: "canonical", Source: "persisted_deals"}
	} else {
		candidate.MetricsProvenance["facts.deals"] = store.MetricProvenance{State: "unavailable", Reason: store.MetricReasonFactsNotPersisted}
	}
	lookup := func() (*store.TradingSystemExecution, error) {
		return p.executions.GetExecutionByIdentity(ctx, candidate.TSName, candidate.IdempotencyKey, candidate.ResultFingerprint)
	}
	tx, err := p.executions.BeginTx(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin publication: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			resultErr = fmt.Errorf("publication result: %v; rollback: %w", resultErr, err)
		}
	}()
	txCtx := store.WithTx(ctx, tx)
	published, inserted, err := p.executions.CreateExecutionWithIdentity(txCtx, &candidate)
	if err != nil {
		return nil, false, fmt.Errorf("create publication identity: %w", err)
	}
	if !inserted {
		if err = tx.Rollback(); err != nil {
			return nil, false, fmt.Errorf("rollback duplicate publication: %w", err)
		}
		winner, err := lookup()
		if err != nil {
			return nil, false, err
		}
		if winner == nil {
			return nil, false, fmt.Errorf("publication winner disappeared")
		}
		return winner, true, nil
	}
	if saveDeals && len(facts) > 0 {
		for _, d := range facts {
			d.ExecutionID = published.ID
		}
		if err = p.deals.SaveDeals(txCtx, facts); err != nil {
			return nil, false, fmt.Errorf("publish deals: %w", err)
		}
	}
	if err = p.generator.reportStore.SaveGeneralReport(txCtx, published.ID, general); err != nil {
		return nil, false, fmt.Errorf("publish general report: %w", err)
	}
	if err = p.generator.reportStore.SaveCapitalReport(txCtx, published.ID, capital); err != nil {
		return nil, false, fmt.Errorf("publish capital report: %w", err)
	}
	for _, data := range dividendReports {
		if err = p.generator.reportStore.SaveDivDispersionReport(txCtx, published.ID, data); err != nil {
			return nil, false, fmt.Errorf("publish dividend report: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		if ctx.Err() == nil {
			winner, lookupErr := lookup()
			if lookupErr != nil {
				return nil, false, fmt.Errorf("commit outcome unknown: %w; identity lookup: %w", err, lookupErr)
			}
			if winner != nil {
				return winner, true, nil
			}
		}
		return nil, false, fmt.Errorf("commit publication: %w", err)
	}
	return published, false, nil
}

// calculatedProvenance применим только к результату текущих калькуляторов.
// Legacy raw никогда не проходит через этот путь без отдельного доказательного normalizer.
func calculatedProvenance(data *store.GeneralReportData) (store.MetricsProvenance, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	provenance := make(store.MetricsProvenance, len(fields))
	for field, value := range fields {
		if field == "unavailable_reasons" {
			continue
		}
		entry := store.MetricProvenance{State: "canonical", Source: string(store.MetricsContractV1)}
		if string(value) == "null" {
			reason := data.UnavailableReasons[field]
			if reason == "" {
				return nil, fmt.Errorf("missing unavailable reason for %s", field)
			}
			entry.State = "unavailable"
			entry.Reason = store.MetricAvailabilityReason(reason)
		}
		provenance["general."+field] = entry
	}
	return provenance, nil
}
