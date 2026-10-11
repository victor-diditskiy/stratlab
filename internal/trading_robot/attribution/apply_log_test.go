package attribution

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestLateResolverLogsApplyStartAndFailure(t *testing.T) {
	t.Parallel()
	for _, unknown := range []bool{false, true} {
		t.Run(map[bool]string{false: "failure", true: "unknown"}[unknown], func(t *testing.T) {
			t.Parallel()
			fake := newFakeAttributionStore()
			fake.addFact(newRawFact("account", "trade"))
			core, logs := observer.New(zap.InfoLevel)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			applier := logTestApplier(func(ctx context.Context, _ *events.TradeEvent) error {
				fact, err := fake.GetRawTrade(ctx, "account", "trade")
				require.NoError(t, err)
				require.Equal(t, "attributed", string(fact.AttributionStatus))
				if unknown {
					cancel()
				}
				return errors.New("write failed")
			})
			resolver := NewLateResolver(NewAttributionService(fake, nil), &fakeEvidenceSource{ev: orderEvidence("ord-1", "identity", "position", "robot")}, applier, zap.New(core))
			outcome, err := resolver.Resolve(ctx, "account", "trade")
			require.NoError(t, err)
			require.Equal(t, ResolvedAttributedApplyFailed, outcome)
			entries := logs.FilterMessage("late attribution apply outcome").All()
			require.Len(t, entries, 2)
			require.Equal(t, "apply_started", entries[0].ContextMap()["outcome"])
			expected := "apply_failed"
			if unknown {
				expected = "apply_unknown"
			}
			require.Equal(t, expected, entries[1].ContextMap()["outcome"])
			for _, entry := range entries {
				fields := entry.ContextMap()
				require.Equal(t, "account", fields["account"])
				require.Equal(t, "trade", fields["trade_id"])
				require.Equal(t, "late_apply", fields["stage"])
				require.NotContains(t, fields, "payload")
				require.NotContains(t, fields, "raw_numbers")
			}
		})
	}
}

func TestExternalDispositionRefusalIsAuditable(t *testing.T) {
	t.Parallel()
	fake := newFakeAttributionStore()
	fake.addFact(newRawFact("account", "trade"))
	core, logs := observer.New(zap.InfoLevel)
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), &fakeDispositionStore{validation: true}, zap.New(core))
	input := fullDispositionInput("invalid")
	input.Actor = ""
	_, err := svc.ApplyDisposition(context.Background(), "account", "trade", input)
	require.Error(t, err)
	entries := logs.All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, "rejected", fields["outcome"])
	require.Equal(t, "account", fields["account"])
	require.Equal(t, "trade", fields["trade_id"])
	require.NotContains(t, fields, "payload")
	fact, err := fake.GetRawTrade(context.Background(), "account", "trade")
	require.NoError(t, err)
	require.Equal(t, "unresolved", string(fact.AttributionStatus))
}

type logTestApplier func(context.Context, *events.TradeEvent) error

func (f logTestApplier) ApplyTrade(ctx context.Context, event *events.TradeEvent) error {
	return f(ctx, event)
}
