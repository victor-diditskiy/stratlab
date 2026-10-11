// raw_intake_test.go — юнит-тесты наблюдаемости raw intake/attribution/quarantine (t-53, phase-4
// task-4.1; VAL-OBS) на фейках store, без БД:
//   - label-схема: только bounded-категории {account, status, source_kind, outcome}; broker/order/
//     trade/transaction IDs и generation_id в labels запрещены (CON-008, OBS-REQ-001, AC-OBS-001);
//   - account — первый динамический label (дисциплина robot-metrics);
//   - инкременты счётчиков исходов intake/attribution/late-apply/disposition;
//   - pull-gauge quarantine по фейковому store (число фактов + возраст от first_received_at, REQ-009);
//   - QuarantineReport: агрегат статусов/возрастов, причина conflict из истории переходов
//     (AC-EDGE-002), реестр source passes доступен отчёту (REQ-019, VAL-OBS).
package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// fakeQuarantineTradeReader — фейк RawQuarantineTradeReader с управляемым агрегатом, фактами и
// историей переходов (причина conflict).
type fakeQuarantineTradeReader struct {
	summary    []store.RawQuarantineStatus
	summaryErr error
	facts      map[store.RawAttributionStatus][]*store.RawTrade
	history    map[string][]*store.RawAttributionTransition
}

func (f *fakeQuarantineTradeReader) QuarantineSummary(context.Context, string) ([]store.RawQuarantineStatus, error) {
	return f.summary, f.summaryErr
}

func (f *fakeQuarantineTradeReader) GetRawTradesByAccount(_ context.Context, _ string, filter store.RawTradeFilter) ([]*store.RawTrade, error) {
	if filter.AttributionStatus == nil {
		return nil, nil
	}
	return f.facts[*filter.AttributionStatus], nil
}

func (f *fakeQuarantineTradeReader) GetAttributionHistory(_ context.Context, _, brokerTradeID string) ([]*store.RawAttributionTransition, error) {
	return f.history[brokerTradeID], nil
}

// fakeSourcePassReader — фейк durable реестра source passes (REQ-019).
type fakeSourcePassReader struct {
	passes []*store.RawSourcePass
}

func (f *fakeSourcePassReader) GetSourcePassesByAccount(context.Context, string, int) ([]*store.RawSourcePass, error) {
	return f.passes, nil
}

// TestRawIntakeMetrics_LabelSchema — AC-OBS-001/CON-008: допустимые динамические labels — только
// account + bounded-категории; никакие broker/order/trade/transaction/generation идентификаторы
// не входят в label-наборы (строковый тест по дескрипторам, до создания series).
func TestRawIntakeMetrics_LabelSchema(t *testing.T) {
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", nil, nil)

	for name, tc := range map[string]struct {
		collector prometheus.Collector
		labels    string
	}{
		"quarantine facts":     {r.quarantineFacts, "{account,status}"},
		"quarantine age":       {r.quarantineAge, "{account,status}"},
		"intake outcomes":      {r.intakeOutcomes, "{account,source_kind,outcome}"},
		"attribution":          {r.attrOutcomes, "{account,outcome}"},
		"late apply":           {r.lateApply, "{account,outcome}"},
		"external disposition": {r.dispositions, "{account,outcome}"},
	} {
		t.Run(name, func(t *testing.T) {
			desc := descriptorString(t, tc.collector)
			assert.Contains(t, desc, "variableLabels: "+tc.labels)
			assert.Contains(t, desc, "constLabels: {}")
			// CON-008/OBS-REQ-001: высококардинальные идентификаторы broker запрещены в labels.
			for _, forbidden := range []string{"trade_id", "order_id", "broker", "transaction", "generation", "pass_id"} {
				assert.NotContains(t, desc, forbidden)
			}
		})
	}
}

// TestRawIntakeMetrics_CounterIncrements — счётчики исходов инкрементируются с account-лейблом
// (первый динамический label) и bounded-категориями.
func TestRawIntakeMetrics_CounterIncrements(t *testing.T) {
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", nil, nil)

	r.RawIntakeOutcome(store.RawSourceKindLive, "stored")
	r.RawIntakeOutcome(store.RawSourceKindLive, "stored")
	r.RawIntakeOutcome(store.RawSourceKindCatchUp, "replay")
	r.RawIntakeOutcome(store.RawSourceKindReplay, "conflict")
	r.RawAttributionOutcome("attributed")
	r.RawAttributionOutcome("no_evidence")
	r.RawLateApplyOutcome("ok")
	r.RawLateApplyOutcome("unknown")
	r.RawDispositionOutcome("applied")
	r.RawDispositionOutcome("rejected")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_raw_intake_total{account="raw-account",outcome="stored",source_kind="live"} 2`)
	assert.Contains(t, body, `trading_raw_intake_total{account="raw-account",outcome="replay",source_kind="catch-up"} 1`)
	assert.Contains(t, body, `trading_raw_intake_total{account="raw-account",outcome="conflict",source_kind="replay"} 1`)
	assert.Contains(t, body, `trading_raw_attribution_total{account="raw-account",outcome="attributed"} 1`)
	assert.Contains(t, body, `trading_raw_attribution_total{account="raw-account",outcome="no_evidence"} 1`)
	assert.Contains(t, body, `trading_raw_late_apply_total{account="raw-account",outcome="ok"} 1`)
	assert.Contains(t, body, `trading_raw_late_apply_total{account="raw-account",outcome="unknown"} 1`)
	assert.Contains(t, body, `trading_raw_disposition_total{account="raw-account",outcome="applied"} 1`)
	assert.Contains(t, body, `trading_raw_disposition_total{account="raw-account",outcome="rejected"} 1`)
}

// TestRawIntakeMetrics_RefreshQuarantine_Gauges — pull-gauge из фейкового store: число фактов по
// статусу и возраст старейшего от first_received_at (REQ-009); пустой статус — явный 0.
func TestRawIntakeMetrics_RefreshQuarantine_Gauges(t *testing.T) {
	now := time.Now().UTC()
	oldestUnresolved := now.Add(-10 * time.Minute)
	reader := &fakeQuarantineTradeReader{
		summary: []store.RawQuarantineStatus{
			{Status: store.RawAttributionUnresolved, Count: 2, OldestFirstReceivedAt: &oldestUnresolved},
		},
		facts: map[store.RawAttributionStatus][]*store.RawTrade{},
	}
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", reader, nil)

	require.NoError(t, r.RefreshQuarantine(context.Background(), now))
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="unresolved"} 2`)
	assert.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="conflict"} 0`)
	assert.Regexp(t, `trading_raw_quarantine_age_seconds\{account="raw-account",status="unresolved"\} (59[5-9]|60[0-5])(\.\d+)?`, body,
		"возраст старейшего unresolved-факта ~600s от first_received_at (REQ-009)")
	assert.Contains(t, body, `trading_raw_quarantine_age_seconds{account="raw-account",status="conflict"} 0`)
}

// TestRawIntakeMetrics_RefreshQuarantine_ErrorKeepsLastSnapshot — при ошибке чтения БД последние
// успешные gauge сохраняются (по образцу Collect; деградация не маскируется нулём).
func TestRawIntakeMetrics_RefreshQuarantine_ErrorKeepsLastSnapshot(t *testing.T) {
	now := time.Now().UTC()
	oldest := now.Add(-time.Minute)
	reader := &fakeQuarantineTradeReader{
		summary: []store.RawQuarantineStatus{
			{Status: store.RawAttributionUnresolved, Count: 3, OldestFirstReceivedAt: &oldest},
		},
	}
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", reader, nil)
	require.NoError(t, r.RefreshQuarantine(context.Background(), now))

	reader.summaryErr = assert.AnError
	require.Error(t, r.RefreshQuarantine(context.Background(), now))
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="unresolved"} 3`,
		"последний успешный снимок сохранён при ошибке чтения")
}

// TestRawIntakeMetrics_QuarantineReport — AC-OBS-001/VAL-OBS: отчёт содержит агрегат статусов и
// возрастов, причину conflict из последней записи истории переходов (AC-EDGE-002), provenance
// факта (REQ-017/REQ-020) и реестр source passes (REQ-019); gauge обновляется pull'ом при чтении.
func TestRawIntakeMetrics_QuarantineReport(t *testing.T) {
	now := time.Now().UTC()
	oldestUnresolved := now.Add(-30 * time.Minute)
	oldestConflict := now.Add(-5 * time.Minute)
	unresolvedStatus := store.RawAttributionUnresolved
	conflictStatus := store.RawAttributionConflict
	reader := &fakeQuarantineTradeReader{
		summary: []store.RawQuarantineStatus{
			{Status: store.RawAttributionUnresolved, Count: 1, OldestFirstReceivedAt: &oldestUnresolved},
			{Status: store.RawAttributionConflict, Count: 1, OldestFirstReceivedAt: &oldestConflict},
		},
		facts: map[store.RawAttributionStatus][]*store.RawTrade{
			unresolvedStatus: {{
				AccountID:         "raw-account",
				BrokerTradeID:     "rt-unresolved-1",
				Symbol:            "SBER@RTSX",
				Side:              "BUY",
				FirstReceivedAt:   oldestUnresolved,
				SourceKind:        store.RawSourceKindLive,
				GenerationID:      ptrRawString("gen-1"),
				AttributionStatus: store.RawAttributionUnresolved,
			}},
			conflictStatus: {{
				AccountID:         "raw-account",
				BrokerTradeID:     "rt-conflict-1",
				Symbol:            "SBER@RTSX",
				Side:              "SELL",
				FirstReceivedAt:   oldestConflict,
				SourceKind:        store.RawSourceKindCatchUp,
				AttributionStatus: store.RawAttributionConflict,
			}},
		},
		history: map[string][]*store.RawAttributionTransition{
			"rt-conflict-1": {{
				ID: 1, AccountID: "raw-account", BrokerTradeID: "rt-conflict-1",
				FromStatus: store.RawAttributionUnresolved, ToStatus: store.RawAttributionConflict,
				Evidence: []byte(`{"source":"order_identity","conflict_reason":"incompatible late evidence"}`),
			}},
		},
	}
	passes := &fakeSourcePassReader{passes: []*store.RawSourcePass{
		{ID: 2, AccountID: "raw-account", SourceKind: store.RawSourceKindLive,
			GenerationID: ptrRawString("gen-2"), StartedAt: now.Add(-time.Minute), Outcome: store.RawPassRunning},
		{ID: 1, AccountID: "raw-account", SourceKind: store.RawSourceKindCatchUp,
			StartedAt: now.Add(-time.Hour), FinishedAt: &now, Outcome: store.RawPassCompleted},
	}}
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", reader, passes)

	report, err := r.QuarantineReport(context.Background(), "raw-account")
	require.NoError(t, err)
	assert.Equal(t, int64(1), report.Unresolved)
	assert.Equal(t, int64(1), report.Conflict)
	assert.InDelta(t, 30*60.0, report.OldestUnresolvedAgeSeconds, 5)
	assert.InDelta(t, 5*60.0, report.OldestConflictAgeSeconds, 5)

	require.Len(t, report.Facts, 2)
	byID := map[string]RawQuarantineFact{}
	for _, f := range report.Facts {
		byID[f.BrokerTradeID] = f
	}
	unresolved := byID["rt-unresolved-1"]
	assert.Equal(t, store.RawAttributionUnresolved, unresolved.Status)
	assert.Equal(t, store.RawSourceKindLive, unresolved.SourceKind)
	assert.True(t, unresolved.HasGeneration, "provenance факта отражён в отчёте (REQ-017)")
	assert.Contains(t, unresolved.Cause, "awaiting attribution evidence", "причина unresolved — нет достаточного evidence (REQ-010/012)")

	conflict := byID["rt-conflict-1"]
	assert.Equal(t, store.RawAttributionConflict, conflict.Status)
	assert.False(t, conflict.HasGeneration, "NULL generation — отсутствующий provenance (REQ-020)")
	assert.Equal(t, "incompatible late evidence", conflict.Cause,
		"причина conflict из последней записи истории переходов (AC-EDGE-002)")

	require.Len(t, report.SourcePasses, 2, "реестр source passes доступен отчёту (REQ-019, VAL-OBS)")
	assert.Equal(t, int64(2), report.SourcePasses[0].ID, "проходы упорядочены от новых к старым")
	assert.Equal(t, store.RawPassRunning, report.SourcePasses[0].Outcome)
	assert.True(t, report.SourcePasses[0].FinishedAt.IsZero(), "running-проход без finished_at")
	assert.Equal(t, store.RawPassCompleted, report.SourcePasses[1].Outcome)

	// Pull on read: gauge обновлены при чтении отчёта (collector-подход).
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="unresolved"} 1`)
	assert.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="conflict"} 1`)
}

// TestRawIntakeMetrics_ReportWithoutReader — без провязанных store-читателей отчёт/gauge недоступны
// с явной ошибкой (не тихий пустой результат).
func TestRawIntakeMetrics_ReportWithoutReader(t *testing.T) {
	m := NewMetrics(nil, nil, "raw-account")
	r := m.NewRawIntakeMetrics("raw-account", nil, nil)
	_, err := r.QuarantineReport(context.Background(), "raw-account")
	require.Error(t, err)
	require.Error(t, r.RefreshQuarantine(context.Background(), time.Now()))
}

func ptrRawString(v string) *string { return &v }

func TestRawIntakeMetrics_ScrapeRefreshesQuarantine(t *testing.T) {
	t.Parallel()
	oldest := time.Now().UTC().Add(-time.Hour)
	reader := &fakeQuarantineTradeReader{summary: []store.RawQuarantineStatus{{Status: store.RawAttributionUnresolved, Count: 7, OldestFirstReceivedAt: &oldest}}}
	m := NewMetrics(nil, nil, "raw-account")
	m.NewRawIntakeMetrics("raw-account", reader, nil)
	body := getBody(t, m.Handler())
	require.Contains(t, body, `trading_raw_quarantine_facts{account="raw-account",status="unresolved"} 7`)
	require.Contains(t, body, `trading_raw_quarantine_collection_up{account="raw-account"} 1`)
}
