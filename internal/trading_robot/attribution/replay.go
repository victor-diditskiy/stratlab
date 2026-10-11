package attribution

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

// ReplayObservationStore фиксирует каждую попытку обработки durable факта.
type ReplayObservationStore interface {
	RecordReplayObservation(context.Context, string, string, string) error
}

// ReplayRecorder принадлежит T53 provenance, а не RECON generations или apply receipt T79.
type ReplayRecorder struct {
	trades      ReplayObservationStore
	coordinator *raw_intake.Coordinator
}

func NewReplayRecorder(trades ReplayObservationStore, coordinator *raw_intake.Coordinator) *ReplayRecorder {
	return &ReplayRecorder{trades: trades, coordinator: coordinator}
}

// SetReplayRecorder вызывается при DI-сборке до трафика.
func (r *LateResolver) SetReplayRecorder(recorder *ReplayRecorder) { r.replay = recorder }

type replayPass struct {
	recorder *ReplayRecorder
	pass     *raw_intake.Pass
}

func (r *LateResolver) beginReplay(ctx context.Context, accountID string) *replayPass {
	if r.replay == nil {
		return nil
	}
	return &replayPass{recorder: r.replay, pass: r.replay.coordinator.BeginPass(ctx, accountID, store.RawSourceKindReplay)}
}

func (p *replayPass) observe(ctx context.Context, fact *store.RawTrade) error {
	if p == nil {
		return nil
	}
	return p.recorder.trades.RecordReplayObservation(ctx, fact.AccountID, fact.BrokerTradeID, *p.pass.GenerationID())
}

func (p *replayPass) finish(ctx context.Context, summary *PendingSummary) {
	if p == nil {
		return
	}
	outcome := store.RawPassCompleted
	if ctx.Err() != nil || summary.Errors > 0 || summary.ApplyFailed > 0 || summary.Conflicted > 0 {
		outcome = store.RawPassFailed
	}
	// Finish ограничивает detached context собственным timeout, включая shutdown.
	p.pass.Finish(context.WithoutCancel(ctx), outcome)
}
