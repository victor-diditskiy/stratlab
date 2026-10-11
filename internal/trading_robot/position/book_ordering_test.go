package position

import (
	"context"
	"runtime"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func TestT65_Recovery_AC_CONC_009(t *testing.T) {
	for _, status := range []string{store.PositionStatusOpen, store.PositionStatusClosing, store.PositionStatusOpening} {
		t.Run(status, func(t *testing.T) {
			positions := newPositionsWith("p-light-stale", status, "BUY")
			positions.pos["p-light-stale"].AccountID = "account-1"
			positions.getByIDHook = func(id string) {
				require.Equal(t, "p-light-stale", id)
				positions.mu.Lock()
				if status == store.PositionStatusOpening {
					positions.pos[id].Status = store.PositionStatusOpen // live open confirmation
				}
				positions.pos[id].Status = store.PositionStatusClosed // subsequent live close
				positions.mu.Unlock()
			}
			ordersFake := newFakeOrders()
			seg := newTestBookFull(positions, newFakeLocalOrders(), ordersFake)
			replacement := &store.FinamPosition{ID: "p-other-pending", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft}
			seg.segMu.Lock()
			seg.byPos["p-light-stale"] = positions.get("p-light-stale")
			seg.bySymbol[testSymbol] = []*store.FinamPosition{seg.byPos["p-light-stale"]}
			seg.pendingPos[testSymbol] = replacement
			seg.segMu.Unlock()

			require.NoError(t, seg.LoadHeld(context.Background(), testSymbol))
			require.Equal(t, store.PositionStatusClosed, positions.get("p-light-stale").Status)
			seg.segMu.Lock()
			_, stalePresent := seg.byPos["p-light-stale"]
			gotPending := seg.pendingPos[testSymbol]
			seg.segMu.Unlock()
			require.False(t, stalePresent, "light restore must not reinsert a closed candidate")
			require.Same(t, replacement, gotPending, "candidate cleanup must preserve another pending owner")
			require.Zero(t, ordersFake.calls, "light restore does not require broker reads")
		})
	}
}

func TestT65_Contract_ObservabilityDescriptors(t *testing.T) {
	exposition, _ := newT65IsolatedMetrics(t)
	assertT65MetricLabelsAreBounded(t, exposition)
}

func TestT65_Recovery_AC_CONC_010(t *testing.T) {
	positions := newFakePositions()
	positions.pos["p-draft-stale"] = &store.FinamPosition{ID: "p-draft-stale", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusDraft}
	positions.getByIDHook = func(id string) {
		require.Equal(t, "p-draft-stale", id)
		positions.mu.Lock()
		positions.pos[id].Status = store.PositionStatusOpening
		positions.mu.Unlock()
	}
	seg := newTestBookFull(positions, newFakeLocalOrders(), newFakeOrders())
	replacement := &store.FinamPosition{ID: "p-replacement", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft}
	seg.segMu.Lock()
	seg.pendingPos[testSymbol] = replacement
	seg.segMu.Unlock()

	require.NoError(t, seg.LoadHeld(context.Background(), testSymbol))
	seg.segMu.Lock()
	got := seg.byPos["p-draft-stale"]
	gotPending := seg.pendingPos[testSymbol]
	seg.segMu.Unlock()
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusOpening, got.Status)
	require.Same(t, replacement, gotPending, "stale draft handling must preserve newer pending ownership")
}

func TestT65_Lifecycle_AC_REC_002(t *testing.T) {
	positions := newFakePositions()
	positions.pos["p-process-closed"] = &store.FinamPosition{ID: "p-process-closed", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusClosed}
	seg := newTestBookFull(positions, newFakeLocalOrders(), newFakeOrders()) // новый in-memory book над persistent store
	require.NoError(t, seg.RestorePositions(context.Background(), "run-after-process-restart", "account-1", testSymbol))
	require.Equal(t, store.PositionStatusClosed, positions.get("p-process-closed").Status)
	require.Zero(t, positions.committedCalls, "process restart must not create a transition for terminal state")
	require.Zero(t, positions.committedEffects, "process restart must preserve terminal audit history")
	seg.segMu.Lock()
	defer seg.segMu.Unlock()
	require.Empty(t, seg.byPos)
	require.Empty(t, seg.pending)
}

func TestT65_Lifecycle_AC_REC_001(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)
	oldID := uuid.New()
	_, outcome, err := seg.HandleStrategySignal(ctx, closeSig(oldID, open.ID))
	require.NoError(t, err)
	require.True(t, outcome.Published)
	closeRef := testOrderRef("o-terminal-close")
	require.NoError(t, positions.ClosePositionRef(ctx, open.ID, closeRef, time.Unix(100, 0).UTC()))
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: oldID, OrderID: closeRef.OrderID, OrderRef: closeRef, Success: true}))
	require.False(t, seg.hasPending(oldID))
	newFacade := NewRobotPositionFacade(seg.book, nil, nil, "robot-1", "robot-1", "account-1", nil)
	newFacade.SetRunID("run-after-terminal-cleanup")
	newID := uuid.New()
	request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, newID))
	require.NoError(t, err)
	require.True(t, outcome.Published, "new run must not inherit the terminal request")
	require.NotNil(t, request)
	require.NotEqual(t, open.ID, request.PositionID)
	require.True(t, seg.hasPending(newID))
}

func TestT65_Lifecycle_AC_REC_005(t *testing.T) {
	positions := newFakePositions()
	positions.pos["p-late-fact"] = &store.FinamPosition{ID: "p-late-fact", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusClosing}
	seg := newTestBookFull(positions, newFakeLocalOrders(), newFakeOrders())
	seg.addClosing(positions.get("p-late-fact"))
	facade := NewRobotPositionFacade(seg.book, nil, nil, "robot-1", "robot-1", "account-1", nil)
	facade.Stop()
	require.NoError(t, seg.book.ApplyOrderState(context.Background(), orderEvent("p-late-fact", "SELL", orders.OrderStatus_ORDER_STATUS_FILLED, 1)))
	require.Equal(t, store.PositionStatusClosed, positions.get("p-late-fact").Status)
	seg.segMu.Lock()
	_, held := seg.byPos["p-late-fact"]
	seg.segMu.Unlock()
	require.False(t, held, "process-level order fact remains active after facade Stop")
}

func TestT65_Lifecycle_AC_REC_006(t *testing.T) {
	seg, _ := newTestBook()
	firstID := uuid.New()
	_, outcome, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, firstID))
	require.NoError(t, err)
	require.True(t, outcome.Published)
	facade := NewRobotPositionFacade(seg.book, nil, nil, "robot-1", "robot-1", "account-1", nil)
	facade.Stop()
	facade.SetRunID("run-after-stop")
	secondID := uuid.New()
	request, outcome, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, secondID))
	require.NoError(t, err)
	require.Nil(t, request)
	require.Equal(t, "in_flight", outcome.Reason)
	require.True(t, seg.hasPending(firstID), "ambiguous old pending remains fail-safe across lifecycle boundaries")
	require.False(t, seg.hasPending(secondID))
}

func TestT65_Result_AC_HAPPY_002_BindsAcceptedOpenEvidence(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	requestID := uuid.New()
	request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
	require.NoError(t, err)
	require.True(t, outcome.Published)
	ref := testOrderRef("open-order")
	streamResult, err := positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: request.PositionID, RobotID: seg.robotID, Operation: store.PositionTransitionMarkOpen,
		OrderRef: &ref, At: time.Unix(100, 0).UTC(),
	})
	require.NoError(t, err)
	seg.addOpen(streamResult.Position)

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	}))
	stored, err := positions.GetPositionByID(ctx, request.PositionID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "late result preserves stream-confirmed open")
	require.NotNil(t, stored.OpenOrderIdentityID)
	require.Equal(t, ref.IdentityID, *stored.OpenOrderIdentityID)
	require.False(t, seg.hasPending(requestID), "exact successful result releases its request")
	require.Equal(t, store.PositionStatusOpen, seg.GetPosition(testSymbol).Status)
}

func TestT65_Ordering_AC_CONC_004_ResultOrderTradeSchedules(t *testing.T) {
	schedules := []struct {
		name  string
		first string
	}{
		{name: "result-first", first: "result"},
		{name: "order-first", first: "order"},
		{name: "trade-first", first: "trade"},
	}
	for _, schedule := range schedules {
		t.Run(schedule.name, func(t *testing.T) {
			seg, positions := newTestBook()
			book := seg.book
			ctx := context.Background()
			p := openHeldPosition(t, seg)
			size := decimal.NewFromInt(5)
			openRef := testOrderRef("open-order")
			positions.mu.Lock()
			positions.pos[p.ID].Size = &size
			positions.pos[p.ID].OpenOrderID = ptrStr(openRef.OrderID)
			positions.pos[p.ID].OpenOrderIdentityID = &openRef.IdentityID
			positions.mu.Unlock()
			p.OpenOrderID = ptrStr(openRef.OrderID)
			p.OpenOrderIdentityID = &openRef.IdentityID

			lo := book.localOrders.(*fakeLocalOrders)
			lo.addAttrOrder(p.ID, "open-order", "BUY", seg.robotID, 5)
			lo.addAttrOrder(p.ID, "close-order", "SELL", seg.robotID, 0)
			closeRef := testOrderRef("close-order")
			lo.mu.Lock()
			for _, order := range lo.orders[p.ID] {
				if order.OrderID == closeRef.OrderID {
					order.IdentityID = closeRef.IdentityID
				} else if order.OrderID == openRef.OrderID {
					order.IdentityID = openRef.IdentityID
				}
			}
			lo.mu.Unlock()
			trades := book.trades.(*fakeTrades)
			_, err := trades.InsertOutcome(ctx, &store.FinamTrade{AccountID: "account-1", TradeID: "t65-entry-" + p.ID,
				OrderID: "open-order", PositionID: p.ID, RobotID: ptrStr(seg.robotID), Symbol: p.Symbol,
				Side: "BUY", Price: 100, Size: decimal.NewFromInt(5), TransactAt: time.Now().UTC()})
			require.NoError(t, err)

			requestID := uuid.New()
			_, outcome, err := seg.HandleStrategySignal(ctx, closeSig(requestID, p.ID))
			require.NoError(t, err)
			require.True(t, outcome.Published)
			operations := map[string]func() error{
				"result": func() error {
					return seg.HandleExecutionResult(ctx, &events.ExecutionResult{
						RequestID: requestID, OrderID: closeRef.OrderID, OrderRef: closeRef, Success: true,
					})
				},
				"order": func() error {
					return book.ApplyOrderState(ctx, events.OrderStateEvent{AccountID: "account-1", OrderID: closeRef.OrderID,
						Comment: seg.robotID + ":" + p.ID + ":SELL", Status: orders.OrderStatus_ORDER_STATUS_FILLED,
						FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5))})
				},
				"trade": func() error {
					return book.ApplyTrade(ctx, &events.TradeEvent{AccountID: "account-1", TradeID: "t65-exit-" + p.ID,
						OrderID: closeRef.OrderID, Comment: seg.robotID + ":" + p.ID + ":SELL", Symbol: p.Symbol,
						Side: v1.Side_SIDE_SELL, Price: 200, Size: decimal.NewFromInt(5), TransactAt: time.Now().UTC()})
				},
			}
			firstGate, restGate := make(chan struct{}), make(chan struct{})
			done := make(map[string]chan error, len(operations))
			for name, operation := range operations {
				done[name] = make(chan error, 1)
				gate := restGate
				if name == schedule.first {
					gate = firstGate
				}
				go func(operation func() error, gate <-chan struct{}, result chan<- error) {
					<-gate
					result <- operation()
				}(operation, gate, done[name])
			}
			wait := func(name string) {
				t.Helper()
				select {
				case err := <-done[name]:
					require.NoError(t, err, name)
				case <-time.After(time.Second):
					t.Fatalf("%s apply did not complete", name)
				}
			}
			close(firstGate)
			wait(schedule.first)
			close(restGate)
			for name := range operations {
				if name != schedule.first {
					wait(name)
				}
			}

			stored, err := positions.GetPositionByID(ctx, p.ID)
			require.NoError(t, err)
			require.Equal(t, store.PositionStatusClosed, stored.Status)
			require.Nil(t, seg.GetPosition(testSymbol), "terminal position removed from canonical book")
			require.False(t, seg.hasPending(requestID), "close result cleanup is idempotent across schedules")
			require.NotNil(t, trades.byID("t65-exit-"+p.ID))
			require.NotNil(t, stored.EntryFillPrice)
			require.Equal(t, 100.0, *stored.EntryFillPrice)
			require.NotNil(t, stored.ExitFillPrice)
			require.Equal(t, 200.0, *stored.ExitFillPrice)
			require.NotNil(t, stored.Profit)
			require.Equal(t, 500.0, *stored.Profit)
		})
	}
}

func TestT65_Result_AC_EDGE_001_CleanupKeepsReplacementPending(t *testing.T) {
	for _, replacementPosition := range []string{"same-position", "different-position"} {
		t.Run(replacementPosition, func(t *testing.T) {
			seg, _ := newTestBook()
			ctx := context.Background()
			requestID := uuid.New()
			request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
			require.NoError(t, err)
			require.True(t, outcome.Published)
			newRequestID := uuid.New()
			pendingPositionID := request.PositionID
			if replacementPosition == "different-position" {
				pendingPositionID = "new-position"
			}
			pe := pendingEntry{requestID: requestID, positionID: request.PositionID, intent: events.IntentOpen}
			seg.segMu.Lock()
			seg.pending[testSymbol] = pendingEntry{requestID: newRequestID, positionID: pendingPositionID, intent: events.IntentOpen}
			seg.segMu.Unlock()

			err = seg.applyOpenResult(ctx, &events.ExecutionResult{
				RequestID: requestID, OrderID: "open-order", OrderRef: testOrderRef("open-order"), Success: true,
			}, testSymbol, pe)
			require.NoError(t, err)
			seg.segMu.Lock()
			current := seg.pending[testSymbol]
			seg.segMu.Unlock()
			require.Equal(t, newRequestID, current.requestID, "cleanup старого result не снимает заменивший его request")
			require.Equal(t, pendingPositionID, current.positionID)
		})
	}
}

func TestT65_Result_AC_STATE_005_OpenEvidenceMismatch(t *testing.T) {
	for _, status := range []string{store.PositionStatusOpening, store.PositionStatusOpen} {
		for _, mismatch := range []string{"empty", "different-order", "different-position", "different-account"} {
			t.Run(status+"/"+mismatch, func(t *testing.T) {
				seg, positions := newTestBook()
				ctx := context.Background()
				requestID := uuid.New()
				request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
				require.NoError(t, err)
				require.True(t, outcome.Published)
				originalRef := testOrderRef("original-open")
				if status == store.PositionStatusOpening {
					_, err = positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
						PositionID: request.PositionID, RobotID: seg.robotID, Operation: store.PositionTransitionAcceptOpen,
						OrderRef: &originalRef,
					})
				} else {
					_, err = positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
						PositionID: request.PositionID, RobotID: seg.robotID, Operation: store.PositionTransitionMarkOpen,
						OrderRef: &originalRef, At: time.Unix(100, 0).UTC(),
					})
				}
				require.NoError(t, err)
				before, err := positions.GetPositionByID(ctx, request.PositionID)
				require.NoError(t, err)
				resultRef := testOrderRef("other-open")
				switch mismatch {
				case "empty":
					resultRef = types.OrderRef{}
				case "different-order":
					resultRef.IdentityID = originalRef.IdentityID
				case "different-position":
					positions.mu.Lock()
					positions.failCommitted = types.ErrIdentityConflict
					positions.mu.Unlock()
				case "different-account":
					resultRef.AccountID = "account-B"
				}
				err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
					RequestID: requestID, OrderID: resultRef.OrderID, OrderRef: resultRef, Success: true,
				})
				require.Error(t, err)
				after, readErr := positions.GetPositionByID(ctx, request.PositionID)
				require.NoError(t, readErr)
				require.Equal(t, before.Status, after.Status)
				require.Equal(t, *before.OpenOrderIdentityID, *after.OpenOrderIdentityID)
				require.Equal(t, *before.OpenOrderID, *after.OpenOrderID)
				require.True(t, seg.hasPending(requestID))
			})
		}
	}
}

func TestT65_Result_AC_STATE_004_LateOpenDoesNotResurrectPosition(t *testing.T) {
	for _, status := range []string{store.PositionStatusDraft, store.PositionStatusClosing, store.PositionStatusClosed, store.PositionStatusFailed, "missing"} {
		t.Run(status, func(t *testing.T) {
			seg, positions := newTestBook()
			ctx := context.Background()
			requestID := uuid.New()
			request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
			require.NoError(t, err)
			require.True(t, outcome.Published)
			if status == "missing" {
				positions.mu.Lock()
				delete(positions.pos, request.PositionID)
				positions.mu.Unlock()
			} else {
				positions.mu.Lock()
				positions.pos[request.PositionID].Status = status
				positions.mu.Unlock()
				seg.segMu.Lock()
				seg.syncCanonicalPositionLocked(positions.get(request.PositionID))
				seg.segMu.Unlock()
			}
			before := seg.GetPosition(testSymbol)
			err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
				RequestID: requestID, OrderID: "open-order", OrderRef: testOrderRef("open-order"), Success: true,
			})
			require.Error(t, err)
			after, readErr := positions.GetPositionByID(ctx, request.PositionID)
			require.NoError(t, readErr)
			if status == "missing" {
				require.Nil(t, after)
			} else {
				require.Equal(t, status, after.Status)
			}
			require.True(t, seg.hasPending(requestID))
			canon := seg.GetPosition(testSymbol)
			if before == nil {
				require.Nil(t, canon)
			} else {
				require.Equal(t, before.Status, canon.Status)
				require.Equal(t, before.ID, canon.ID)
			}
		})
	}
}

func TestT65_Ordering_RegistryRetainsEntryForWaiters(t *testing.T) {
	seg, _ := newTestBook()
	releaseHolder := seg.book.lockPosition("position-1")
	waiterAcquired := make(chan struct{})
	releaseWaiter := make(chan struct{})
	waiterDone := make(chan struct{})
	go func() {
		defer close(waiterDone)
		unlock := seg.book.lockPosition("position-1")
		close(waiterAcquired)
		<-releaseWaiter
		unlock()
	}()

	deadline := time.Now().Add(time.Second)
	for {
		seg.book.mu.Lock()
		entry := seg.book.positionLocks["position-1"]
		refs := 0
		if entry != nil {
			refs = entry.refs
		}
		seg.book.mu.Unlock()
		if refs == 2 {
			break
		}
		require.Less(t, time.Now(), deadline, "waiter должен зарегистрировать ссылку до блокировки")
		runtime.Gosched()
	}

	releaseHolder()
	select {
	case <-waiterAcquired:
	case <-time.After(time.Second):
		t.Fatal("waiter не получил lock после освобождения holder")
	}
	seg.book.mu.Lock()
	entry := seg.book.positionLocks["position-1"]
	seg.book.mu.Unlock()
	require.NotNil(t, entry, "entry живёт, пока waiter держит lock")

	close(releaseWaiter)
	<-waiterDone
	seg.book.mu.Lock()
	_, retained := seg.book.positionLocks["position-1"]
	seg.book.mu.Unlock()
	require.False(t, retained, "последний release удаляет keyed entry")
}

func TestT65_Ordering_AC_CONC_007_IndependentPositionProgress(t *testing.T) {
	seg, positions := newTestBook()
	positionB := &store.FinamPosition{RobotID: seg.robotID, Symbol: "OTHER", Side: "BUY", Status: store.PositionStatusOpening, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(context.Background(), positionB))
	ref := testOrderRef("position-b-order")
	robotID, runID, positionID, symbol, side := seg.robotID, seg.runID, positionB.ID, positionB.Symbol, "BUY"
	localOrders := seg.book.localOrders.(*fakeLocalOrders)
	localOrders.mu.Lock()
	localOrders.known[ref.IdentityID] = store.KnownOrder{Ref: ref, RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &side}
	localOrders.mu.Unlock()
	releaseA := seg.book.lockPosition("position-A")
	completedB := make(chan error, 1)
	go func() {
		completedB <- seg.book.ApplyOrderState(context.Background(), events.OrderStateEvent{
			AccountID: "account-1", OrderID: ref.OrderID, Comment: robotID + ":" + positionID + ":BUY",
			Status: orders.OrderStatus_ORDER_STATUS_NEW,
		})
	}()
	select {
	case err := <-completedB:
		require.NoError(t, err)
	case <-time.After(time.Second):
		releaseA()
		t.Fatal("позиция B должна применяться до освобождения lock позиции A")
	}
	releaseA()
	stored, err := positions.GetPositionByID(context.Background(), positionB.ID)
	require.NoError(t, err)
	require.NotNil(t, stored.OpenOrderIdentityID)
	require.Equal(t, ref.IdentityID, *stored.OpenOrderIdentityID)
}

func TestT65_Result_AC_SEC_001_ForeignAccountDoesNotMutatePosition(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	requestID := uuid.New()
	request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
	require.NoError(t, err)
	require.True(t, outcome.Published)
	foreignRef := testOrderRef("foreign-order")
	foreignRef.AccountID = "account-B"
	err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: requestID, OrderID: foreignRef.OrderID, OrderRef: foreignRef, Success: true,
	})
	require.Error(t, err)
	after, readErr := positions.GetPositionByID(ctx, request.PositionID)
	require.NoError(t, readErr)
	require.Equal(t, store.PositionStatusOpening, after.Status)
	require.Nil(t, after.OpenOrderID)
	require.Nil(t, after.OpenOrderIdentityID)
	require.True(t, seg.hasPending(requestID))
}

func TestT65_Ordering_AC_CONC_001_ResultFirstThenCloseFill(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)
	requestID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(requestID, open.ID))
	require.NoError(t, err)
	ref := testOrderRef("close-order")
	localOrders := seg.book.localOrders.(*fakeLocalOrders)
	robotID, runID, positionID, symbol := seg.robotID, seg.runID, open.ID, open.Symbol
	openSide, closeSide := "BUY", "SELL"
	openIdentity := uuid.New()
	localOrders.mu.Lock()
	localOrders.known[openIdentity] = store.KnownOrder{
		Ref:     types.OrderRef{AccountID: "account-1", IdentityID: openIdentity, OrderID: "open-order"},
		RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &openSide,
		ObservedFilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
	}
	localOrders.known[ref.IdentityID] = store.KnownOrder{
		Ref: ref, RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &closeSide,
		ObservedFilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
	}
	localOrders.mu.Unlock()

	releaseResult := make(chan struct{})
	entered := make(chan store.PositionTransitionCommand, 1)
	positions.mu.Lock()
	positions.committedBarrier = releaseResult
	positions.committedEntered = entered
	positions.mu.Unlock()
	resultDone := make(chan error, 1)
	go func() {
		resultDone <- seg.HandleExecutionResult(ctx, &events.ExecutionResult{
			RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
		})
	}()
	select {
	case command := <-entered:
		require.Equal(t, store.PositionTransitionMarkClosing, command.Operation)
	case <-time.After(time.Second):
		close(releaseResult)
		t.Fatal("result не дошёл до committed transition")
	}
	streamDone := make(chan error, 1)
	go func() {
		streamDone <- seg.book.ApplyOrderState(ctx, events.OrderStateEvent{
			AccountID: "account-1", OrderID: ref.OrderID, Comment: robotID + ":" + positionID + ":SELL",
			Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
		})
	}()

	deadline := time.Now().Add(time.Second)
	for {
		seg.book.mu.Lock()
		entry := seg.book.positionLocks[positionID]
		refs := 0
		if entry != nil {
			refs = entry.refs
		}
		seg.book.mu.Unlock()
		if refs == 2 {
			break
		}
		require.Less(t, time.Now(), deadline, "order stream должен ждать под тем же position lock")
		runtime.Gosched()
	}
	close(releaseResult)
	require.NoError(t, <-resultDone)
	require.NoError(t, <-streamDone)
	stored, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, stored.Status)
	require.Nil(t, seg.GetPosition(open.Symbol))
	require.False(t, seg.hasPending(requestID))
}

func TestT65_Ordering_AC_CONC_002_StreamFirstThenTerminalResult(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)
	requestID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(requestID, open.ID))
	require.NoError(t, err)
	ref := testOrderRef("close-order")
	localOrders := seg.book.localOrders.(*fakeLocalOrders)
	robotID, runID, positionID, symbol := seg.robotID, seg.runID, open.ID, open.Symbol
	openSide, closeSide := "BUY", "SELL"
	openIdentity := uuid.New()
	localOrders.mu.Lock()
	localOrders.known[openIdentity] = store.KnownOrder{
		Ref:     types.OrderRef{AccountID: "account-1", IdentityID: openIdentity, OrderID: "open-order"},
		RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &openSide,
		ObservedFilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
	}
	localOrders.known[ref.IdentityID] = store.KnownOrder{
		Ref: ref, RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &closeSide,
		ObservedFilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
	}
	localOrders.mu.Unlock()

	event := events.OrderStateEvent{
		AccountID: "account-1", OrderID: ref.OrderID, Comment: robotID + ":" + positionID + ":SELL",
		Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(5)),
	}
	require.NoError(t, seg.book.ApplyOrderState(ctx, event))
	stored, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, stored.Status)
	require.True(t, seg.hasPending(requestID), "stream fact не владеет result pending")

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	}))
	stored, err = positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, stored.Status)
	require.Nil(t, seg.GetPosition(open.Symbol))
	require.False(t, seg.hasPending(requestID))
}

func TestT65_Ordering_AC_CONC_003_OpenResultAndFillSchedules(t *testing.T) {
	for _, schedule := range []string{"result-first", "stream-first"} {
		t.Run(schedule, func(t *testing.T) {
			seg, positions := newTestBook()
			ctx := context.Background()
			requestID := uuid.New()
			request, outcome, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, requestID))
			require.NoError(t, err)
			require.True(t, outcome.Published)
			ref := testOrderRef("open-order")
			robotID, runID, positionID, symbol, side := seg.robotID, seg.runID, request.PositionID, testSymbol, "BUY"
			localOrders := seg.book.localOrders.(*fakeLocalOrders)
			localOrders.mu.Lock()
			localOrders.known[ref.IdentityID] = store.KnownOrder{
				Ref: ref, RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &side,
			}
			localOrders.mu.Unlock()
			result := &events.ExecutionResult{RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true}
			event := events.OrderStateEvent{
				AccountID: "account-1", OrderID: ref.OrderID, Comment: robotID + ":" + positionID + ":BUY",
				Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(1)),
			}
			if schedule == "result-first" {
				require.NoError(t, seg.HandleExecutionResult(ctx, result))
				require.NoError(t, seg.book.ApplyOrderState(ctx, event))
			} else {
				require.NoError(t, seg.book.ApplyOrderState(ctx, event))
				require.NoError(t, seg.HandleExecutionResult(ctx, result))
			}
			stored, err := positions.GetPositionByID(ctx, request.PositionID)
			require.NoError(t, err)
			require.Equal(t, store.PositionStatusOpen, stored.Status)
			require.Equal(t, store.PositionStatusOpen, seg.GetPosition(testSymbol).Status)
			require.False(t, seg.hasPending(requestID))
		})
	}
}
