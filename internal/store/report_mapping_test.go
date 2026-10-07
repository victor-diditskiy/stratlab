package store

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestT67GeneralReportMapping(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	ctx := context.Background()
	id := uuid.NewString()
	data := &GeneralReportData{}
	provenance := MetricsProvenance{}
	// Разные значения всех полей выявляют перестановку scan/insert, в том числе дат и bars.
	values := reflect.ValueOf(data).Elem()
	for i := 0; i < values.NumField(); i++ {
		field := values.Field(i)
		if field.Kind() != reflect.Pointer {
			continue
		}
		field.Set(reflect.New(field.Type().Elem()))
		switch field.Elem().Kind() {
		case reflect.Int:
			field.Elem().SetInt(int64(i + 1))
		case reflect.Float64:
			field.Elem().SetFloat(float64(i) + .125)
		case reflect.Struct:
			field.Elem().Set(reflect.ValueOf(time.Date(2025, 1, i+1, 0, 0, 0, 0, time.UTC)))
		}
		key := values.Type().Field(i).Tag.Get("json")
		provenance["general."+key] = MetricProvenance{State: "canonical", Source: "fixture"}
	}
	zero := 0.0
	data.ProfitPercent = &zero
	data.PayoffRatio = t67ReportPointer(.5)
	data.SharpeRatio = nil
	data.MaxDrawdownDate = nil
	data.MaxConsecutiveWins = nil
	data.TotalWinProfit = nil
	data.UnavailableReasons = map[string]string{"sharpe_ratio": string(MetricReasonUndefined), "max_drawdown_date": "no_drawdown", "max_consecutive_wins": "missing_order", "total_win_profit": "missing_provenance"}
	provenance["general.max_drawdown_date"] = MetricProvenance{State: "unavailable", Reason: "no_drawdown"}
	provenance["general.max_consecutive_wins"] = MetricProvenance{State: "unknown", Reason: "missing_order"}
	data.AvgBars = t67ReportPointer(1.5)
	provenance["general.sharpe_ratio"] = MetricProvenance{State: "unavailable", Reason: MetricReasonUndefined}
	raw, err := json.Marshal(provenance)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,result_fingerprint,metrics_contract_version,metrics_context,metrics_provenance)
 VALUES($1,'mapping','key','2025-01-01','2026-01-01','mapping','t67-v1','{"risk_free_rate":0,"metrics_contract_version":"t67-v1"}',$2)`, id, string(raw))
	require.NoError(t, err)
	reports := NewReportStore(db)
	require.NoError(t, reports.SaveGeneralReport(ctx, id, data))
	found, err := reports.GetGeneralReport(ctx, id)
	require.NoError(t, err)
	require.Equal(t, data, found)
	list, cursor, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{ExecutionID: id})
	require.NoError(t, err)
	require.Empty(t, cursor)
	require.Len(t, list, 1)
	require.Equal(t, *data, list[0].Data)
	require.Equal(t, provenance, list[0].MetricsProvenance)
	require.NotNil(t, list[0].MetricsContext.RiskFreeRate)
	require.Equal(t, 0.0, *list[0].MetricsContext.RiskFreeRate)
	// Одно доказанное нулевое значение участвует в распределении; NULL не участвует.
	distribution, err := reports.GetMetricDistribution(ctx, "profit_percent", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	require.Equal(t, 1, distribution.Total)
	require.NotNil(t, distribution.Min)
	require.Zero(t, *distribution.Min)
	_, err = reports.GetMetricDistribution(ctx, "math_expectation", GeneralReportFiltersV2{}, "")
	require.Error(t, err)
	empty, err := reports.GetMetricDistribution(ctx, "sharpe_ratio", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	require.Zero(t, empty.Total)
	require.Nil(t, empty.Min)
	require.Nil(t, empty.Max)
	require.Nil(t, empty.P50)
	// Два известных значения с одним timestamp проверяют min/max и устойчивую пагинацию.
	secondID := uuid.NewString()
	_, err = db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,result_fingerprint,metrics_provenance,parameters)
 VALUES($1,'mapping','second','2025-01-01','2026-01-01','second',$2,$3)`, secondID, string(raw), `{"quote'key":"v'alue"}`)
	require.NoError(t, err)
	second := *data
	second.ProfitPercent = t67ReportPointer(.123456789)
	second.PayoffRatio = t67ReportPointer(1.5)
	require.NoError(t, reports.SaveGeneralReport(ctx, secondID, &second))
	canonicalDistribution, err := reports.GetMetricDistribution(ctx, "payoff_ratio", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	legacyDistribution, err := reports.GetMetricDistribution(ctx, "win_rate", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	require.Equal(t, canonicalDistribution, legacyDistribution)
	require.Equal(t, 2, legacyDistribution.Total)
	require.Equal(t, .5, *legacyDistribution.Min)
	require.Equal(t, 1.5, *legacyDistribution.Max)
	require.Equal(t, 1.0, *legacyDistribution.P50)
	canonicalFilter, _, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{TSName: "mapping", ByMetrics: &FilterByMetrics{PayoffRatio: &ValueFilter{GTE: t67ReportPointer(.5)}}})
	require.NoError(t, err)
	legacyFilter, _, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{TSName: "mapping", ByMetrics: &FilterByMetrics{WinRate: &ValueFilter{GTE: t67ReportPointer(.5)}}})
	require.NoError(t, err)
	require.Len(t, canonicalFilter, 2)
	require.Equal(t, []string{canonicalFilter[0].ID, canonicalFilter[1].ID}, []string{legacyFilter[0].ID, legacyFilter[1].ID})
	_, err = db.Exec(`UPDATE reports_general SET created_at='2025-01-01' WHERE execution_id IN ($1,$2)`, id, secondID)
	require.NoError(t, err)
	firstPage, cursor, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{TSName: "mapping", BatchSize: 1})
	require.NoError(t, err)
	require.Len(t, firstPage, 1)
	require.NotEmpty(t, cursor)
	secondPage, nextCursor, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{TSName: "mapping", BatchSize: 1, Cursor: cursor})
	require.NoError(t, err)
	require.Len(t, secondPage, 1)
	require.Empty(t, nextCursor)
	require.NotEqual(t, firstPage[0].ID, secondPage[0].ID)
	distribution, err = reports.GetMetricDistribution(ctx, "profit_percent", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	require.Equal(t, 2, distribution.Total)
	require.Zero(t, *distribution.Min)
	require.Equal(t, .123456789, *distribution.Max)
	filtered, _, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{Parameters: map[string][]interface{}{"quote'key": {"v'alue"}}})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, secondID, filtered[0].ExecutionID)
	filtered, _, err = reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{ByMetrics: &FilterByMetrics{ProfitPercent: &ValueFilter{Equal: &zero}}})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, id, filtered[0].ExecutionID)
	// Отсутствие evidence скрывает даже ненулевые counts/sums, сохраняя исходный raw row.
	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_provenance='{}' WHERE id=$1`, id)
	require.NoError(t, err)
	found, err = reports.GetGeneralReport(ctx, id)
	require.NoError(t, err)
	require.Len(t, found.UnavailableReasons, len(generalMetricColumns))
	require.Equal(t, "missing_provenance", found.UnavailableReasons["total_profit"])
	found.UnavailableReasons = nil
	require.Equal(t, &GeneralReportData{}, found)
	var total float64
	require.NoError(t, db.QueryRow(`SELECT total_profit FROM reports_general WHERE execution_id=$1`, id).Scan(&total))
	require.Equal(t, *data.TotalProfit, total)
	unknownExcluded, _, err := reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{TSName: "mapping", ByMetrics: &FilterByMetrics{ProfitPercent: &ValueFilter{GTE: t67ReportPointer(0.0)}}})
	require.NoError(t, err)
	require.Len(t, unknownExcluded, 1)
	require.Equal(t, secondID, unknownExcluded[0].ExecutionID, "a stored numeric value without provenance must not pass canonical filters")
	knownDistribution, err := reports.GetMetricDistribution(ctx, "profit_percent", GeneralReportFiltersV2{TSName: "mapping"}, "")
	require.NoError(t, err)
	require.Equal(t, 1, knownDistribution.Total)
	require.Equal(t, .123456789, *knownDistribution.Min)
}
