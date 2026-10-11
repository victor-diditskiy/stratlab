// attribution_metrics_test.go — юнит-тесты счётчиков переходов attribution и исходов позднего apply
// (t-53, phase-4 task-4.1; REQ-016, AC-OBS-002) на существующих фейках пакета:
//   - исходы late resolver (attributed/no_evidence/conflict/already_attributed/error) — bounded-набор;
//   - исходы late apply (ok/error/unknown) по REQ-016: unknown — timeout/cancellation оставил
//     результат apply неизвестным; ошибка apply не откатывает attribution (CON-002);
//   - исходы external disposition (applied/replay/conflict_recorded/rejected/disposition_conflict).
package attribution

import (
	"context"
	"sync"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// recordingResolverMetrics — фейк ResolverMetrics/DispositionMetrics: собирает исходы по стадиям.
type recordingResolverMetrics struct {
	mu          sync.Mutex
	attribution []string
	lateApply   []string
	disposition []string
}

func (r *recordingResolverMetrics) RawAttributionOutcome(outcome string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attribution = append(r.attribution, outcome)
}

func (r *recordingResolverMetrics) RawLateApplyOutcome(outcome string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lateApply = append(r.lateApply, outcome)
}

func (r *recordingResolverMetrics) RawDispositionOutcome(outcome string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.disposition = append(r.disposition, outcome)
}

func (r *recordingResolverMetrics) count(list []string, outcome string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, o := range list {
		if o == outcome {
			n++
		}
	}
	return n
}

func newMetricsResolver(fake *fakeAttributionStore, source EvidenceSource, applier TradeApplier, m *recordingResolverMetrics) *LateResolver {
	resolver := newTestResolver(fake, source, applier)
	resolver.SetMetrics(m)
	return resolver
}

func TestLateResolver_MetricsAttributedAndApplyOk(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-m-ok"
	fake.addFact(newRawFact(accountID, tradeID))
	metrics := &recordingResolverMetrics{}
	resolver := newMetricsResolver(fake,
		&fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")},
		&fakeApplier{}, metrics)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Equal(t, ResolvedAttributed, outcome)
	assert.Equal(t, 1, metrics.count(metrics.attribution, "attributed"))
	assert.Equal(t, 1, metrics.count(metrics.lateApply, "ok"), "успешный apply → bounded исход ok (REQ-016)")

	// Повторный resolve — уже attributed (совместимый повтор, REQ-015).
	outcome, err = resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Equal(t, ResolvedAlreadyAttributed, outcome)
	assert.Equal(t, 1, metrics.count(metrics.attribution, "already_attributed"))
	assert.Equal(t, 1, metrics.count(metrics.lateApply, "ok"), "второй apply не запускается — исход ok не дублируется")
}

func TestLateResolver_MetricsNoEvidenceAndConflictAndError(t *testing.T) {
	const accountID = "acc-1"
	// no_evidence: lookup вернул nil (placement_unknown, REQ-012).
	fake := newFakeAttributionStore()
	fake.addFact(newRawFact(accountID, "rt-m-none"))
	metrics := &recordingResolverMetrics{}
	resolver := newMetricsResolver(fake, &fakeEvidenceSource{ev: nil}, &fakeApplier{}, metrics)
	outcome, err := resolver.Resolve(context.Background(), accountID, "rt-m-none")
	require.NoError(t, err)
	require.Equal(t, ResolvedNoEvidence, outcome)
	assert.Equal(t, 1, metrics.count(metrics.attribution, "no_evidence"))

	// conflict: противоречивое evidence (identity refusal, AC-EDGE-002).
	fake2 := newFakeAttributionStore()
	fake2.addFact(newRawFact(accountID, "rt-m-conflict"))
	metrics2 := &recordingResolverMetrics{}
	resolver2 := newMetricsResolver(fake2,
		&fakeEvidenceSource{err: &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "sources disagree"}},
		&fakeApplier{}, metrics2)
	outcome, err = resolver2.Resolve(context.Background(), accountID, "rt-m-conflict")
	require.NoError(t, err)
	require.Equal(t, ResolvedConflict, outcome)
	assert.Equal(t, 1, metrics2.count(metrics2.attribution, "conflict"))

	// error: инфраструктурная ошибка lookup — bounded «error», факт остаётся unresolved.
	fake3 := newFakeAttributionStore()
	fake3.addFact(newRawFact(accountID, "rt-m-err"))
	metrics3 := &recordingResolverMetrics{}
	resolver3 := newMetricsResolver(fake3, &fakeEvidenceSource{err: errors.New("db unavailable")}, &fakeApplier{}, metrics3)
	_, err = resolver3.Resolve(context.Background(), accountID, "rt-m-err")
	require.Error(t, err)
	assert.Equal(t, 1, metrics3.count(metrics3.attribution, "error"))
}

func TestLateResolver_MetricsLateApplyErrorAndUnknown(t *testing.T) {
	// error: apply вернул ошибку при живом контексте (AC-OBS-002); attribution НЕ откатывается.
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-m-apply-err"
	fake.addFact(newRawFact(accountID, tradeID))
	metrics := &recordingResolverMetrics{}
	resolver := newMetricsResolver(fake,
		&fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")},
		&fakeApplier{err: errors.New("persist failed")}, metrics)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Equal(t, ResolvedAttributedApplyFailed, outcome)
	assert.Equal(t, 1, metrics.count(metrics.lateApply, "error"))
	assert.Equal(t, 1, metrics.count(metrics.attribution, "attributed"), "attribution durable — исход attributed")

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionAttributed, fact.AttributionStatus, "ошибка apply не откатывает attribution (CON-002)")

	// unknown: timeout/cancellation — исход apply неизвестен (REQ-016/AC-OBS-002).
	fake2 := newFakeAttributionStore()
	fake2.addFact(newRawFact(accountID, "rt-m-apply-unknown"))
	metrics2 := &recordingResolverMetrics{}
	resolver2 := newMetricsResolver(fake2,
		&fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")},
		&fakeApplier{err: errors.New("context deadline exceeded")}, metrics2)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // отмена до apply: результат apply неизвестен
	outcome, err = resolver2.Resolve(ctx, accountID, "rt-m-apply-unknown")
	require.NoError(t, err, "unknown-исход не является ошибкой resolver: attribution durable")
	require.Equal(t, ResolvedAttributedApplyFailed, outcome)
	assert.Equal(t, 1, metrics2.count(metrics2.lateApply, "unknown"), "cancellation → bounded исход unknown (REQ-016)")
}

func TestLateResolver_MetricsNilNoOp(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-m-nil"
	fake.addFact(newRawFact(accountID, tradeID))
	// nil — no-op (DI не провязан); SetMetrics(nil) не сбрасывает подключённый рекордер.
	resolver := newTestResolver(fake,
		&fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")},
		&fakeApplier{})
	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Equal(t, ResolvedAttributed, outcome)

	metrics := &recordingResolverMetrics{}
	resolver.SetMetrics(metrics)
	resolver.SetMetrics(nil)
	_, err = resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, 1, metrics.count(metrics.attribution, "already_attributed"))
}

func TestExternalDispositionService_MetricsOutcomes(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-m-disp"
	fake.addFact(newRawFact(accountID, tradeID))
	metrics := &recordingResolverMetrics{}
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)
	svc.SetMetrics(metrics)
	ctx := context.Background()

	_, err := svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, 1, metrics.count(metrics.disposition, "applied"))

	// Идемпотентный повтор — replay (CON-010).
	_, err = svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, 1, metrics.count(metrics.disposition, "replay"))

	// Конфликт ключа — disposition_conflict (CON-010: сохранённое не заменяется).
	_, err = svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-2"))
	require.Error(t, err)
	assert.Equal(t, 1, metrics.count(metrics.disposition, "disposition_conflict"))

	// Неполное disposition — rejected (AC-ERR-002; валидация store, фейк с validation=true).
	fake2 := newFakeAttributionStore()
	fake2.addFact(newRawFact(accountID, "rt-m-disp-rejected"))
	metrics2 := &recordingResolverMetrics{}
	svc2 := NewExternalDispositionService(NewAttributionService(fake2, nil), &fakeDispositionStore{validation: true}, nil)
	svc2.SetMetrics(metrics2)
	in := fullDispositionInput("op-1")
	in.Reason = ""
	_, err = svc2.ApplyDisposition(ctx, accountID, "rt-m-disp-rejected", in)
	require.Error(t, err)
	assert.Equal(t, 1, metrics2.count(metrics2.disposition, "rejected"))

	// Disposition на attributed — conflict_recorded (REQ-011).
	fake3 := newFakeAttributionStore()
	fake3.addFact(newRawFact(accountID, "rt-m-disp-conflict"))
	_, err = fake3.MarkAttributedWithEvidence(ctx, accountID, "rt-m-disp-conflict",
		store.RawAttributionUnresolved, mustMarshal(orderEvidence("ord-1", "i", "p", "r")))
	require.NoError(t, err)
	metrics3 := &recordingResolverMetrics{}
	svc3 := NewExternalDispositionService(NewAttributionService(fake3, nil), newFakeDispositionStore(), nil)
	svc3.SetMetrics(metrics3)
	_, err = svc3.ApplyDisposition(ctx, accountID, "rt-m-disp-conflict", fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, 1, metrics3.count(metrics3.disposition, "conflict_recorded"))
}
