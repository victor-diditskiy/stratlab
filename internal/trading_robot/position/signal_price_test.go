// signal_price_test.go — юнит-тесты прокладки цены сигнала и size в позицию (t-34, task-3.2, треб.
// 1/2/5, §7). draft хранит signal_entry_price и size (определяются до создания draft); SetSignalExitPrice
// пишет signal_exit_price на ПРИНЯТОМ close-сигнале (отклонённый не пишет); RevertClosing не очищает.
package position

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// openSignalPrice то же, что openSignal, но с close-ценой свечи сигнала (task-3.1 заполняет Price).
func openSignalPrice(symbol string, requestID uuid.UUID, price float64) *events.StrategySignal {
	sig := openSignal(symbol, requestID)
	sig.Price = &price
	return sig
}

// TestBook_OpenPersistsSizeAndSignalEntryPrice — AC-HAPPY.2/task-3.2, треб. 1/5: созданная позиция несёт
// size (магнитуда открытия) и signal_entry_price (close-цена свечи сигнала); обе сохраняются в БД.
// Размер определяется риск-слоем ДО создания позиции (не из сигнала; AC-EDGE-RISK.2): draft создаётся с
// size+signal_entry_price, затем MarkOpening переводит в opening (t-32) — стоимость/цена не теряются.
func TestBook_OpenPersistsSizeAndSignalEntryPrice(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")

	req, oc, err := seg.HandleStrategySignal(context.Background(),
		openSignalPrice(testSymbol, uuid.New(), 123.45))
	require.NoError(t, err)
	require.True(t, oc.Published)

	// Позиция создана (opening, т.к. MarkOpening вызывается сразу) с size и signal_entry_price.
	all := positions.all()
	require.Len(t, all, 1)
	d := all[0]
	require.Equal(t, store.PositionStatusOpening, d.Status, "draft сразу переводится в opening (t-32)")
	require.NotNil(t, d.Size, "позиция несёт size")
	assert.True(t, d.Size.Equal(decimal.NewFromInt(4)), "size из риск-слоя")
	require.NotNil(t, d.SignalEntryPrice, "позиция несёт signal_entry_price")
	assert.Equal(t, 123.45, *d.SignalEntryPrice)
	assert.Equal(t, req.PositionID, d.ID, "request связан с созданной позицией")
}

// TestBook_OpenPriceNil_NoSignalEntry — signal_entry_price остаётся nil, если сигнал без цены (safety:
// цена сигнала — из стратегии universal_classic; прочие пути/тесты могут слю nil), size сохраняется.
func TestBook_OpenPriceNil_NoSignalEntry(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")

	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Published)

	all := positions.all()
	require.Len(t, all, 1)
	assert.Nil(t, all[0].SignalEntryPrice, "без цены сигнала signal_entry_price nil")
	require.NotNil(t, all[0].Size, "size сохраняется всегда")
}

// TestBook_CloseAccepted_WritesSignalExitPrice — AC-HAPPY/task-3.2, треб. 2: на ПРИНЯТОМ close-сигнале
// (после гейтов) SetSignalExitPrice пишет signal_exit_price (close-цена решения). Отклонённый сигнал
// (no_position / position_id_mismatch) НЕ пишет.
func TestBook_CloseAccepted_WritesSignalExitPrice(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	seg := newTestBookFull(positions, lo, newFakeOrders())
	ctx := context.Background()

	// Подтверждённая open-позиция в каноне и БД (стрим уже снял гейт reconciled).
	openPos := openHeldPosition(t, seg)

	// Принятый close-сигнал с ценой.
	cp := 200.0
	_, ocClose, err := seg.HandleStrategySignal(ctx, &events.StrategySignal{
		Intent: events.IntentClose, Symbol: testSymbol, Side: 0,
		RequestID: uuid.New(), PositionID: openPos.ID, Price: &cp,
	})
	require.NoError(t, err)
	require.True(t, ocClose.Published, "close-сигнал принят (PositionID совпал)")

	got, err := positions.GetPositionByID(ctx, openPos.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.SignalExitPrice, "на принятом close-сигнале пишется signal_exit_price")
	assert.Equal(t, 200.0, *got.SignalExitPrice)
}

// TestBook_CloseRejected_DoesNotWriteSignalExitPrice — отклонённый close-сигнал (no_position /
// position_id_mismatch / in_flight) НЕ пишет signal_exit_price (гейты ДО SetSignalExitPrice, §7).
func TestBook_CloseRejected_DoesNotWriteSignalExitPrice(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	seg := newTestBookFull(positions, lo, newFakeOrders())
	ctx := context.Background()

	// Открытая позиция в каноне и БД (reconciled).
	openPos := openHeldPosition(t, seg)

	// Отклонён: PositionID сигнала не совпадает с открытой позицией (N5, AC-EDGE.4).
	cp := 300.0
	_, ocClose, err := seg.HandleStrategySignal(ctx, &events.StrategySignal{
		Intent: events.IntentClose, Symbol: testSymbol, Side: 0,
		RequestID: uuid.New(), PositionID: "chuzhoi-pos", Price: &cp,
	})
	require.NoError(t, err)
	require.True(t, ocClose.Rejected)
	require.Equal(t, "no_position", ocClose.Reason)

	got, err := positions.GetPositionByID(ctx, openPos.ID)
	require.NoError(t, err)
	assert.Nil(t, got.SignalExitPrice, "отклонённый close-сигнал НЕ пишет signal_exit_price")

	// Снятие pending после режекта: повторный close-сигнал с правильным PositionID — вновь не гейт in_flight.
	_, ocClose2, err := seg.HandleStrategySignal(ctx, &events.StrategySignal{
		Intent: events.IntentClose, Symbol: testSymbol, Side: 0,
		RequestID: uuid.New(), PositionID: openPos.ID, Price: &cp,
	})
	require.NoError(t, err)
	require.True(t, ocClose2.Published, "после режекта сигнал разблокирован")

	got2, err := positions.GetPositionByID(ctx, openPos.ID)
	require.NoError(t, err)
	require.NotNil(t, got2.SignalExitPrice, "повторный принятый close-сигнал пишет цену")
	assert.Equal(t, 300.0, *got2.SignalExitPrice)
}
