package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestT67ReportJSONProjection(t *testing.T) {
	t.Run("general field evidence and aliases", func(t *testing.T) {
		raw := json.RawMessage(`{"profit_percent":50,"total_profit":0,"avg_bars":1.5,"payoff_ratio":3,"win_rate":999,"math_expectation":8}`)
		before := string(raw)
		projected, err := projectReportJSON(ReportTypeGeneral, raw, MetricsProvenance{
			"general.total_profit":   {State: "canonical"},
			"general.avg_bars":       {State: "canonical"},
			"general.payoff_ratio":   {State: "canonical"},
			"general.profit_percent": {State: "unknown", Reason: MetricReasonInsufficientEvidence},
		})
		require.NoError(t, err)
		var value map[string]any
		require.NoError(t, json.Unmarshal(projected, &value))
		require.Nil(t, value["profit_percent"])
		require.Equal(t, 0.0, value["total_profit"])
		require.Equal(t, 1.5, value["avg_bars"])
		require.Equal(t, 3.0, value["win_rate"])
		require.NotContains(t, value, "math_expectation")
		require.Equal(t, "insufficient_evidence", value["unavailable_reasons"].(map[string]any)["profit_percent"])
		require.Equal(t, before, string(raw))
	})
	t.Run("capital unknown and canonical zero", func(t *testing.T) {
		raw := json.RawMessage(`{"capital_curve":[{"date":"2025-01-01","capital":100,"profit_rub":0,"profit_percent":0},{"date":"2025-01-02","capital":-1,"profit_rub":-101,"profit_percent":null,"unavailable_reason":"nonpositive_equity"}]}`)
		for _, canonical := range []bool{false, true} {
			provenance := MetricsProvenance{}
			if canonical {
				provenance["capital.capital_curve"] = MetricProvenance{State: "canonical"}
			}
			projected, err := projectReportJSON(ReportTypeCapital, raw, provenance)
			require.NoError(t, err)
			var value struct {
				Curve []map[string]any `json:"capital_curve"`
			}
			require.NoError(t, json.Unmarshal(projected, &value))
			require.Len(t, value.Curve, 2)
			if canonical {
				require.Equal(t, 100.0, value.Curve[0]["capital"])
				require.Equal(t, 0.0, value.Curve[0]["profit_percent"])
				require.Equal(t, "nonpositive_equity", value.Curve[1]["unavailable_reasons"].(map[string]any)["profit_percent"])
			} else {
				require.Nil(t, value.Curve[0]["capital"])
				require.Nil(t, value.Curve[0]["profit_percent"])
			}
		}
		projected, err := projectReportJSON(ReportTypeCapital, raw, MetricsProvenance{
			"capital.capital_curve":  {State: "canonical"},
			"capital.profit_percent": {State: "unknown", Reason: "explicit_override"},
		})
		require.NoError(t, err)
		require.Contains(t, string(projected), `"profit_percent":null`)
		require.Contains(t, string(projected), `"profit_percent":"explicit_override"`)
	})
	t.Run("deal arrays are not guessed", func(t *testing.T) {
		projected, err := projectReportJSON(ReportTypeDealList,
			json.RawMessage(`{"deals":[{"ticker":"TEST","profit_rel":0.5,"daily_mfe":[1,2],"size":9223372036854775807}]}`),
			MetricsProvenance{"deal_list.size": {State: "canonical"}})
		require.NoError(t, err)
		require.Contains(t, string(projected), `"daily_mfe":null`)
		require.Contains(t, string(projected), `"profit_rel":null`)
		require.Contains(t, string(projected), `"size":9223372036854775807`)
		require.Contains(t, string(projected), `"ticker":"TEST"`)
	})
	t.Run("dividend display strings", func(t *testing.T) {
		raw := json.RawMessage(`{"items":[{"div_profit_percent":"12,50%","div_count_percent":"0,00%","deal_profit_percent":"N/A","mfe_percent":"5,00%"}]}`)
		projected, err := projectReportJSON(ReportTypeDivDispersion, raw, nil)
		require.NoError(t, err)
		require.JSONEq(t, string(raw), string(projected))
	})
	t.Run("invalid shapes fail", func(t *testing.T) {
		for _, raw := range []string{`null`, `[]`, `{"capital_curve":42}`, `{"capital_curve":[null]}`} {
			_, err := projectReportJSON(ReportTypeCapital, json.RawMessage(raw), nil)
			require.Error(t, err, raw)
		}
	})
}

func TestT67ReportJSONReadPaths(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	ctx := context.Background()
	id := uuid.NewString()
	_, err = db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,result_fingerprint,metrics_context,metrics_provenance)
 VALUES($1,'raw-projection','key','2025-01-01','2026-01-01','raw-projection','{"metrics_contract_version":"t67-v1","risk_free_rate":0}',
 '{"general.total_profit":{"state":"canonical"}}')`, id)
	require.NoError(t, err)
	s := NewReportStore(db)
	raw := json.RawMessage(`{"total_profit":0,"profit_percent":50,"math_expectation":99}`)
	require.NoError(t, s.SaveReport(ctx, &Report{ExecutionID: id, ReportType: ReportTypeGeneral, Data: raw}))
	detail, err := s.GetReportsByExecutionID(ctx, id)
	require.NoError(t, err)
	list, err := s.FindBy(ctx, ReportFilters{ExecutionID: id})
	require.NoError(t, err)
	require.Equal(t, detail, list)
	require.Len(t, detail, 1)
	require.NotNil(t, detail[0].MetricsContext.RiskFreeRate)
	require.Zero(t, *detail[0].MetricsContext.RiskFreeRate)
	require.Equal(t, "canonical", detail[0].MetricsProvenance["general.total_profit"].State)
	require.Contains(t, string(detail[0].Data), `"profit_percent":null`)
	require.Contains(t, string(detail[0].Data), `"total_profit":0`)
	require.NotContains(t, string(detail[0].Data), "math_expectation")
	var stored string
	require.NoError(t, db.QueryRow(`SELECT data FROM reports WHERE execution_id=$1`, id).Scan(&stored))
	require.JSONEq(t, string(raw), stored)
	// У legacy execution контекст отсутствует; это unknown, а не ошибка декодирования.
	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_context=NULL, metrics_provenance='{}' WHERE id=$1`, id)
	require.NoError(t, err)
	detail, err = s.GetReportsByExecutionID(ctx, id)
	require.NoError(t, err)
	require.Nil(t, detail[0].MetricsContext)
	require.Contains(t, string(detail[0].Data), `"total_profit":null`)
	// Проверяем SQL GROUP BY ветку label-фильтра вместе с новыми metadata columns.
	labelID, valueID := uuid.NewString(), uuid.NewString()
	_, err = db.Exec(`INSERT INTO execution_labels(id,name) VALUES($1,'t67_projection')`, labelID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO execution_label_values(id,label_id,value) VALUES($1,$2,'fixture')`, valueID, labelID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO execution_label_bindings(execution_id,label_value_id) VALUES($1,$2)`, id, valueID)
	require.NoError(t, err)
	list, err = s.FindBy(ctx, ReportFilters{ExecutionID: id, LabelNames: []string{"t67_projection"}})
	require.NoError(t, err)
	require.Equal(t, detail, list)
	// Execution detail, identity cache и legacy lookup используют тот же статус поля.
	executions := NewExecutionStore(db)
	for _, canonical := range []bool{false, true} {
		provenance := `{}`
		if canonical {
			provenance = `{"execution.profit_rel":{"state":"canonical"}}`
		}
		_, err = db.Exec(`UPDATE trading_system_executions SET profit_rel=0.5,metrics_provenance=$2 WHERE id=$1`, id, provenance)
		require.NoError(t, err)
		byID, err := executions.GetExecutionByID(ctx, id)
		require.NoError(t, err)
		byIdentity, err := executions.GetExecutionByIdentity(ctx, "raw-projection", "key", "raw-projection")
		require.NoError(t, err)
		byKey, err := executions.GetExecutionByIdempotencyKey(ctx, "raw-projection", "key")
		require.NoError(t, err)
		for _, execution := range []*TradingSystemExecution{byID, byIdentity, byKey} {
			require.NotNil(t, execution)
			if canonical {
				require.NotNil(t, execution.ProfitRel)
				require.Equal(t, .5, *execution.ProfitRel)
			} else {
				require.Nil(t, execution.ProfitRel)
			}
		}
	}
}
