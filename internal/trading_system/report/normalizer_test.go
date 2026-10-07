package report

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestT67LegacyRecalculationRequiresCompleteFactsAndUsesCanonicalCalculators(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 3)
	rate, capital := 0.05, 1000.0
	context := &store.MetricsContext{
		Version: store.MetricsContractV1, RiskFreeRate: &rate, StartCapital: &capital,
		From: &from, To: &to, Calendar: &store.MetricCalendar{Source: "fixture", Dates: []time.Time{from, from.AddDate(0, 0, 1), from.AddDate(0, 0, 2), to}},
		FactsPersisted: true, InputOrderPersisted: true,
	}
	ordinal := 0
	snapshot := store.LegacyMetricsSnapshot{
		Raw: json.RawMessage(`{"execution":{"total_deals":1}}`), Context: context,
		Deals:   []*store.Deal{{ExecutionID: "legacy", Type: store.DealTypeLong, InDate: from, OutDate: to, Profit: 100, ProfitRel: 0.1, Commission: 2, ReportOrdinal: &ordinal}},
		Capital: map[string]json.RawMessage{"capital-report": json.RawMessage(`{"capital_curve":[]}`)},
	}
	patch, ok, err := recalculateLegacyFacts(snapshot)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "0.1", string(patch.Values["general.profit_percent"]))
	require.Equal(t, "0.1", string(patch.Values["execution.profit_rel"]))
	require.Contains(t, string(patch.Capital["capital-report"]), `"capital":1100`)
	require.Equal(t, "canonical", patch.Provenance["general.profit_percent"].State)
	require.Equal(t, "canonical", patch.Provenance["capital.capital_curve"].State)

	snapshot.Context.RiskFreeRate = nil
	patch, ok, err = recalculateLegacyFacts(snapshot)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "0.1", string(patch.Values["general.profit_percent"]))
	require.Equal(t, "unavailable", patch.Provenance["general.sharpe_ratio"].State)
	require.Equal(t, store.MetricReasonMissingInput, patch.Provenance["general.sharpe_ratio"].Reason)

	snapshot.Context.RiskFreeRate = &rate
	snapshot.Context.Calendar = nil
	patch, ok, err = recalculateLegacyFacts(snapshot)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "100", string(patch.Values["general.total_profit"]))
	require.Equal(t, "unavailable", patch.Provenance["general.max_drawdown"].State)
	require.Equal(t, store.MetricAvailabilityReason("missing_calendar"), patch.Provenance["general.max_drawdown"].Reason)
	require.Empty(t, patch.Capital)
	require.Equal(t, "unavailable", patch.Provenance["capital.capital_curve"].State)
	require.Equal(t, store.MetricAvailabilityReason("missing_calendar"), patch.Provenance["capital.capital_curve"].Reason)

	snapshot.Context.Calendar = &store.MetricCalendar{Source: "fixture", Dates: []time.Time{from, from.AddDate(0, 0, 1), from.AddDate(0, 0, 2), to}}
	snapshot.Raw = json.RawMessage(`{"execution":{"total_deals":2}}`)
	snapshot.Deals = []*store.Deal{
		{ExecutionID: "legacy", Type: store.DealTypeLong, InDate: from, OutDate: to, Profit: 100, ProfitRel: 0.1, ReportOrdinal: nil},
		{ExecutionID: "legacy", Type: store.DealTypeLong, InDate: from, OutDate: to, Profit: -50, ProfitRel: -0.05, ReportOrdinal: nil},
	}
	patch, ok, err = recalculateLegacyFacts(snapshot)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "50", string(patch.Values["general.total_profit"]))
	require.Equal(t, "unavailable", patch.Provenance["general.consecutive_loss_drag"].State)
	require.Equal(t, store.MetricAvailabilityReason("missing_order"), patch.Provenance["general.consecutive_loss_drag"].Reason)

	snapshot.Raw = json.RawMessage(`{"execution":{"total_deals":1}}`)
	snapshot.Deals = nil
	patch, ok, err = recalculateLegacyFacts(snapshot)
	require.NoError(t, err)
	require.False(t, ok)
	require.Empty(t, patch.Values)
	snapshot.Context.Version = "future-contract"
	_, _, err = recalculateLegacyFacts(snapshot)
	require.ErrorContains(t, err, "invalid legacy recalculation context")
}

func TestT67LegacyRecalculationPersistsFactsAndPartialMetrics(t *testing.T) {
	db := t67PublisherDB(t)
	ctx := context.Background()
	id := uuid.NewString()
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	capital := 1000.0
	metricContext := store.MetricsContext{
		Version: store.MetricsContractV1, StartCapital: &capital, From: &from, To: &to,
		Calendar:       &store.MetricCalendar{Source: "fixture-calendar", Dates: []time.Time{from, from.AddDate(0, 0, 1), to}},
		FactsPersisted: true, InputOrderPersisted: true,
	}
	var err error
	_, err = db.Exec(`INSERT INTO securities(id,trade_code) VALUES(987654321,'T67TEST')`)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,total_deals,profit_rel,parameters,result_fingerprint,metrics_provenance)
VALUES($1::uuid,'legacy-recalc',$2,$3,$4,1,50,'{}','legacy:' || $1::text,'{"execution.profit_rel":{"state":"unknown"}}')`, id, id, from, to)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO reports_general(execution_id) VALUES($1)`, id)
	require.NoError(t, err)
	capitalReportIDs := make([]string, 2)
	for i := range capitalReportIDs {
		require.NoError(t, db.QueryRow(`INSERT INTO reports(execution_id,report_type,data) VALUES($1,'capital','{"capital_curve":[]}') RETURNING id`, id).Scan(&capitalReportIDs[i]))
	}
	_, err = db.Exec(`INSERT INTO deals(execution_id,ticker,deal_type,in_date,out_date,size,commission,profit,profit_rel,mfe_date,mae_date,report_ordinal)
VALUES($1,'T67TEST','long',$2,$3,1,2,100,0.1,$3,$3,0)`, id, from, to)
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE trading_system_executions e SET metrics_legacy_raw=jsonb_build_object(
'execution',jsonb_build_object('total_deals',1),'general',(SELECT to_jsonb(g) FROM reports_general g WHERE g.execution_id=e.id),
'capital',(SELECT jsonb_agg(to_jsonb(r)) FROM reports r WHERE r.execution_id=e.id AND r.report_type='capital')) WHERE id=$1`, id)
	require.NoError(t, err)

	result, err := NewLegacyNormalizer(store.NewMetricsNormalizationStore(db)).NormalizeBatchWithContext(
		ctx, nil, LegacyRecalculationManifest{id: metricContext}, "", 1)
	require.NoError(t, err)
	require.Equal(t, 1, result.Processed)
	var executionProfit, totalProfit, generalProfit float64
	require.NoError(t, db.QueryRow(`SELECT profit_rel FROM trading_system_executions WHERE id=$1`, id).Scan(&executionProfit))
	require.NoError(t, db.QueryRow(`SELECT total_profit,profit_percent FROM reports_general WHERE execution_id=$1`, id).Scan(&totalProfit, &generalProfit))
	require.Equal(t, 0.1, executionProfit)
	require.Equal(t, 100.0, totalProfit)
	require.Equal(t, 0.1, generalProfit)
	var sharpeState, sharpeReason string
	require.NoError(t, db.QueryRow(`SELECT metrics_provenance->'general.sharpe_ratio'->>'state',metrics_provenance->'general.sharpe_ratio'->>'reason' FROM trading_system_executions WHERE id=$1`, id).Scan(&sharpeState, &sharpeReason))
	require.Equal(t, "unavailable", sharpeState)
	require.Equal(t, "missing_input", sharpeReason)
	for _, reportID := range capitalReportIDs {
		var capitalValue float64
		require.NoError(t, db.QueryRow(`SELECT (data->'capital_curve'->(jsonb_array_length(data->'capital_curve')-1)->>'capital')::float8 FROM reports WHERE id=$1`, reportID).Scan(&capitalValue))
		require.Equal(t, 1100.0, capitalValue)
	}
	_, err = NewLegacyNormalizer(store.NewMetricsNormalizationStore(db)).NormalizeBatchWithContext(
		ctx, nil, LegacyRecalculationManifest{id: metricContext}, "", 1)
	require.NoError(t, err)
	for _, reportID := range capitalReportIDs {
		var capitalValue float64
		require.NoError(t, db.QueryRow(`SELECT (data->'capital_curve'->(jsonb_array_length(data->'capital_curve')-1)->>'capital')::float8 FROM reports WHERE id=$1`, reportID).Scan(&capitalValue))
		require.Equal(t, 1100.0, capitalValue)
	}
}

func TestT67LegacyConversionEvidence(t *testing.T) {
	snapshot := store.LegacyMetricsSnapshot{Raw: json.RawMessage(`{"execution":{"profit_rel":50},"general":{"profit_percent":50,"win_rate":3}}`), Provenance: store.MetricsProvenance{}}
	proof := LegacyFieldEvidence{Writer: "fixture-writer", Reference: "manifest:row-specific", FormulaVersion: store.MetricsContractV1, Unit: "percentage_points"}
	patch, err := buildLegacyConversion(snapshot, nil)
	require.NoError(t, err)
	require.Empty(t, patch.Values)
	require.Empty(t, patch.Provenance)
	patch, err = buildLegacyConversion(snapshot, map[string]LegacyFieldEvidence{"execution.profit_rel": proof, "general.profit_percent": proof})
	require.NoError(t, err)
	require.Equal(t, "0.5", string(patch.Values["execution.profit_rel"]))
	require.Equal(t, "0.5", string(patch.Values["general.profit_percent"]))
	snapshot.Provenance = patch.Provenance
	patch, err = buildLegacyConversion(snapshot, map[string]LegacyFieldEvidence{"execution.profit_rel": proof})
	require.NoError(t, err)
	require.Empty(t, patch.Values)
	bad := proof
	bad.Reference = ""
	_, err = buildLegacyConversion(store.LegacyMetricsSnapshot{Raw: snapshot.Raw}, map[string]LegacyFieldEvidence{"execution.profit_rel": bad})
	require.ErrorContains(t, err, "incomplete")
	_, err = buildLegacyConversion(snapshot, map[string]LegacyFieldEvidence{"general.payoff_ratio": proof})
	require.ErrorContains(t, err, "percentage points")
	proof.Unit = "canonical"
	patch, err = buildLegacyConversion(snapshot, map[string]LegacyFieldEvidence{"general.payoff_ratio": proof})
	require.NoError(t, err)
	require.Equal(t, "3", string(patch.Values["general.payoff_ratio"]))
	value, err := convertLegacyNumber(json.RawMessage(`0.123456789012345678901234567890`), "percentage_points")
	require.NoError(t, err)
	require.Equal(t, "0.0012345678901234567890123456789", string(value))
}

func TestT67LegacyNormalizationBatches(t *testing.T) {
	db := t67PublisherDB(t)
	ctx := context.Background()
	ids := []string{"00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002", "00000000-0000-0000-0000-000000000003"}
	manifest := LegacyEvidenceManifest{}
	for i, id := range ids {
		_, err := db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,profit_rel,result_fingerprint)
 VALUES($1::uuid,'normalizer',$2,'2025-01-01','2026-01-01',50,'legacy:' || $2)`, id, id)
		require.NoError(t, err)
		var reportID string
		require.NoError(t, db.QueryRow(`INSERT INTO reports(execution_id,report_type,data) VALUES($1,'capital',
 '{"capital_curve":[{"date":"2025-01-01","capital":150,"profit_rub":50,"profit_percent":50}]}') RETURNING id`, id).Scan(&reportID))
		_, err = db.Exec(`INSERT INTO reports_general(execution_id,profit_percent) VALUES($1,50)`, id)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO reports(execution_id,report_type,data) VALUES($1,'general','{"profit_percent":50}')`, id)
		require.NoError(t, err)
		// Тот же immutable snapshot shape, который создаёт migration 101.
		_, err = db.Exec(`UPDATE trading_system_executions e SET metrics_legacy_raw=jsonb_build_object(
 'execution',jsonb_build_object('profit_rel',50),'general',(SELECT to_jsonb(g) FROM reports_general g WHERE g.execution_id=e.id),
 'capital',(SELECT jsonb_agg(to_jsonb(r)) FROM reports r WHERE r.execution_id=e.id AND r.report_type='capital')) WHERE id=$1`, id)
		require.NoError(t, err)
		if i < 2 {
			proof := LegacyFieldEvidence{Writer: "points-fixture", Reference: "manifest:" + id, FormulaVersion: store.MetricsContractV1, Unit: "percentage_points"}
			manifest[id] = map[string]LegacyFieldEvidence{"execution.profit_rel": proof, "capital.profit_percent": proof, "general.profit_percent": proof}
		}
	}
	s := store.NewMetricsNormalizationStore(db)
	n := NewLegacyNormalizer(s)
	_, err := n.NormalizeBatch(ctx, manifest, "", 0)
	require.Error(t, err)
	first, err := n.NormalizeBatch(ctx, manifest, "", 1)
	require.NoError(t, err)
	require.Equal(t, 1, first.Processed)
	require.Equal(t, ids[0], first.Cursor)
	require.False(t, first.Done)
	// Сбой после записи capital, но до metadata откатывает оба значения.
	_, err = db.Exec(`CREATE FUNCTION t67_reject_normalization() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF NEW.id='00000000-0000-0000-0000-000000000002' AND NEW.metrics_provenance <> OLD.metrics_provenance THEN
 RAISE EXCEPTION 'injected normalization failure'; END IF; RETURN NEW; END $$`)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE TRIGGER t67_reject_normalization BEFORE UPDATE ON trading_system_executions FOR EACH ROW EXECUTE FUNCTION t67_reject_normalization()`)
	require.NoError(t, err)
	failed, err := n.NormalizeBatch(ctx, manifest, first.Cursor, 2)
	require.ErrorContains(t, err, "injected normalization failure")
	require.Equal(t, first.Cursor, failed.Cursor)
	require.Zero(t, failed.Processed)
	var profit, capitalProfit float64
	require.NoError(t, db.QueryRow(`SELECT profit_rel FROM trading_system_executions WHERE id=$1`, ids[1]).Scan(&profit))
	require.NoError(t, db.QueryRow(`SELECT (data->'capital_curve'->0->>'profit_percent')::numeric FROM reports WHERE execution_id=$1 AND report_type='capital'`, ids[1]).Scan(&capitalProfit))
	require.Equal(t, 50.0, profit)
	require.Equal(t, 50.0, capitalProfit)
	_, err = db.Exec(`DROP TRIGGER t67_reject_normalization ON trading_system_executions`)
	require.NoError(t, err)
	// Новый normalizer instance имитирует restart процесса с сохранённым committed cursor.
	restartedNormalizer := NewLegacyNormalizer(store.NewMetricsNormalizationStore(db))
	resumed, err := restartedNormalizer.NormalizeBatch(ctx, manifest, failed.Cursor, 3)
	require.NoError(t, err)
	require.Equal(t, 2, resumed.Processed)
	require.True(t, resumed.Done)
	// Конкурентные повторы берут row lock и не делят canonical второй раз.
	var wg sync.WaitGroup
	errors := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := n.NormalizeBatch(ctx, manifest, "", 3)
			errors <- err
		}()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	for i, id := range ids {
		execution, err := store.NewExecutionStore(db).GetExecutionByID(ctx, id)
		require.NoError(t, err)
		if i < 2 {
			require.NotNil(t, execution.ProfitRel)
			require.Equal(t, .5, *execution.ProfitRel)
		} else {
			require.Nil(t, execution.ProfitRel)
		}
		var rawProfit float64
		require.NoError(t, db.QueryRow(`SELECT (metrics_legacy_raw->'execution'->>'profit_rel')::numeric FROM trading_system_executions WHERE id=$1`, id).Scan(&rawProfit))
		require.Equal(t, 50.0, rawProfit)
		reports, err := store.NewReportStore(db).GetReportsByExecutionID(ctx, id)
		require.NoError(t, err)
		require.Len(t, reports, 2)
		for _, report := range reports {
			if i < 2 {
				require.Contains(t, string(report.Data), `"profit_percent":0.5`)
			} else {
				require.Contains(t, string(report.Data), `"profit_percent":null`)
			}
		}
		general, err := store.NewReportStore(db).GetGeneralReport(ctx, id)
		require.NoError(t, err)
		if i < 2 {
			require.NotNil(t, general.ProfitPercent)
			require.Equal(t, .5, *general.ProfitPercent)
		} else {
			require.Nil(t, general.ProfitPercent)
		}
	}
	// Callback error/cancellation не продвигает persistence.
	err = s.NormalizeLegacyExecution(ctx, ids[2], func(store.LegacyMetricsSnapshot) (store.LegacyMetricsPatch, error) {
		return store.LegacyMetricsPatch{}, fmt.Errorf("interrupted before commit")
	})
	require.ErrorContains(t, err, "interrupted")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	result, err := n.NormalizeBatch(cancelled, manifest, first.Cursor, 2)
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, first.Cursor, result.Cursor)
}
