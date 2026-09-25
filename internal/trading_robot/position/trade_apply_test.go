// trade_apply_test.go — юнит-тесты трейд-ленты (t-34 phase-4): атрибуция (task-4.1), сохранение и
// классификация (task-4.2), пересчёт агрегатов и рассинхрон (task-4.3/4.4), per-position сериализация
// двух лент (task-4.5). Против фейков (fakePositions/fakeLocalOrders/fakeTrades), без БД.
package position

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// tradeEvent строит событие сделки (comms-метка robotID:positionID:side; orderID — биржевой id заявки).
func tradeEvent(tradeID, orderID, comment string, price, size float64, side v1.Side) *events.TradeEvent {
	return &events.TradeEvent{
		TradeID: tradeID, OrderID: orderID, Comment: comment, Symbol: testSymbol, Side: side,
		Price: price, Size: decimal.NewFromFloat(size), TransactAt: time.Now().UTC(),
	}
}

// seedClosedPosition кладёт ЗАКРЫТУЮ позицию в фейк с проставленными обеими заявками и сигнальными
// ценами; локальные заявки (write-through filled) — источник полноты закрывающей (инвариант §9).
func seedClosedPosition(t *testing.T, positions *fakePositions, lo *fakeLocalOrders, openFill, closeFill int64) *store.FinamPosition {
	t.Helper()
	entry, exit := float64(100), float64(200)
	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusClosed, Exchange: "finam",
		OpenOrderID: ptrStr("o-open"), CloseOrderID: ptrStr("o-close"),
		SignalEntryPrice: &entry, SignalExitPrice: &exit,
	}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	lo.addOrderFilled(p.ID, "o-open", "BUY", openFill)
	lo.addOrderFilled(p.ID, "o-close", "SELL", closeFill)
	return p
}

// seedOpenPosition кладёт ОТКРЫТУЮ позицию (NULL-метрики, AC-EDGE.3). Локальные заявки тест добавляет
// сам (по needs) — атрибуция тестов идёт по метке comment, GetOrderByID не используется.
func seedOpenPosition(t *testing.T, positions *fakePositions, _ *fakeLocalOrders) *store.FinamPosition {
	t.Helper()
	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen, Exchange: "finam",
		OpenOrderID: ptrStr("o-open"), SignalEntryPrice: ptrFloat64(100),
	}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	return p
}

func ptrFloat64(v float64) *float64 { return &v }

// ——— Атрибуция (task-4.1) ———

// TestApplyTrade_AttributeByOrderID — AC-HAPPY.3: приоритет order_id → localOrders; трейд сохранён с
// position_id/robot_id/run_id из заявки. Метка отсутствует/игнорируется.
func TestApplyTrade_AttributeByOrderID(t *testing.T) {
	seg, positions := newTestBookRisk(nil)
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo)
	lo.addAttrOrder(p.ID, "o-open", "BUY", "robot-1", 5)

	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-1", "o-open", "robot-1:chuzhoy:BUY", 100, 2, v1.Side_SIDE_BUY)))

	stored := trades.byID("t-1")
	require.NotNil(t, stored, "трейд сохранён")
	require.Equal(t, p.ID, stored.PositionID, "position_id из локальной заявки (не из метки)")
	require.NotNil(t, stored.RobotID)
	require.Equal(t, "robot-1", *stored.RobotID)
	require.Equal(t, p.Symbol, stored.Symbol)
}

// TestApplyTrade_AttributeByLabel — AC-HAPPY.4: фолбэк по метке comment, когда order_id не резолвится
// в localOrders; позиция существует и RobotID совпадает.
func TestApplyTrade_AttributeByLabel(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo) // локальная заявка НЕ для order_id из события

	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-2", "o-unknown", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY)))

	stored := trades.byID("t-2")
	require.NotNil(t, stored)
	require.Equal(t, p.ID, stored.PositionID, "атрибуция по метке")
	require.NotNil(t, stored.RobotID)
	require.Equal(t, "robot-1", *stored.RobotID)
}

// TestApplyTrade_AttributeLoopbackOnErr — AC-ERR.4: сбой чтения localOrders не эскалирует — фолбэк по
// метке; трейд всё равно атрибуируется, критической ошибки нет.
func TestApplyTrade_AttributeLoopbackOnErr(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo)
	lo.fail = assertErr{} // сбой GetOrderByID

	err := seg.book.ApplyTrade(ctx, tradeEvent("t-3", "o-unknown", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY))
	require.NoError(t, err, "AC-ERR.4: нет критической остановки при сбое чтения заявки")
	require.NotNil(t, trades.byID("t-3"), "фолбэк по метке применил трейд")
}

// TestApplyTrade_ExternalIgnored — AC-EDGE.8: нерезолвимое ни по order_id, ни по метке → сторонний трейд
// логируется, строка в finam_trades НЕ создаётся, метрики/канон не меняются.
func TestApplyTrade_ExternalIgnored(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	seedOpenPosition(t, positions, lo)

	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-x", "o-foreign", "hacker:pos0:BUY", 100, 2, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-y", "o-foreign", "robot-1:nonexistent:BUY", 100, 2, v1.Side_SIDE_BUY)))

	require.Nil(t, trades.byID("t-x"), "сторонний трейд не создаёт строку")
	require.Nil(t, trades.byID("t-y"), "трейд несуществующей позиции не создаёт строку")
}

// TestApplyTrade_IdempotentTradeID — AC-EDGE.10: дубль trade_id не плодит вторую строку и повторный
// пересчёт не меняет агрегат.
func TestApplyTrade_IdempotentTradeID(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5)
	ev := tradeEvent("t-dup", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY)
	require.NoError(t, seg.book.ApplyTrade(ctx, ev))
	require.NoError(t, seg.book.ApplyTrade(ctx, ev)) // реплей

	require.NotNil(t, trades.byID("t-dup"))
	sum := 0
	trades.mu.Lock()
	for _, x := range trades.trades {
		if x.TradeID == "t-dup" {
			sum++
		}
	}
	trades.mu.Unlock()
	require.Equal(t, 1, sum, "дубль trade_id не дублирует строку")
}

// TestApplyTrade_NoMergeAcrossPositions — AC-EDGE.11: две позиции одного символа не склеиваются —
// атрибуция идёт только по positionID (из метки/order_id), поиск по «символ+сторона» запрещён.
func TestApplyTrade_NoMergeAcrossPositions(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p1 := seedOpenPosition(t, positions, lo)
	p2 := &store.FinamPosition{RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(context.Background(), p2))

	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-a", "o-x", "robot-1:"+p1.ID+":BUY", 100, 1, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-b", "o-x", "robot-1:"+p2.ID+":BUY", 101, 1, v1.Side_SIDE_BUY)))

	require.Equal(t, p1.ID, trades.byID("t-a").PositionID)
	require.Equal(t, p2.ID, trades.byID("t-b").PositionID)
}

// ——— Классификация и пересчёт (task-4.2/4.3) ———

// TestRecalc_Closed_FullMetrics — AC-HAPPY.5/6: на закрытой позиции классификация по order_id
// (вход→open, выход→close) даёт entry/exit_fill (VWAP), profit по фактическому объёму выхода, slippage.
func TestRecalc_Closed_FullMetrics(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5) // entry sig=100, exit sig=200
	// Вход: два трейда 1шт@100 и 4шт@101 → VWAP=(100·1+101·4)/5=100.8; выход: 5шт@200 → VWAP=200.
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e1", "o-open", "robot-1:"+p.ID+":BUY", 100, 1, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e2", "o-open", "robot-1:"+p.ID+":BUY", 101, 4, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL)))

	got, _ := positions.GetPositionByID(ctx, p.ID)
	require.NotNil(t, got, "продат: агрегаты пересчитаны на догоне")
	require.NotNil(t, got.EntryFillPrice)
	require.InEpsilon(t, 100.8, *got.EntryFillPrice, 1e-9, "VWAP входа")
	require.NotNil(t, got.ExitFillPrice)
	require.InEpsilon(t, 200.0, *got.ExitFillPrice, 1e-9, "VWAP выхода")
	require.NotNil(t, got.Profit)
	require.InEpsilon(t, (200.0-100.8)*5, *got.Profit, 1e-6, "long profit = (exit−entry)·qty_filled(выхода)")
	require.NotNil(t, got.SlippageEntry)
	require.InEpsilon(t, 0.8, *got.SlippageEntry, 1e-9, "|entry_fill − signal_entry|")
	require.NotNil(t, got.SlippageExit)
	require.InDelta(t, 0.0, *got.SlippageExit, 1e-9, "|exit_fill − signal_exit| = 0")
}

// TestRecalc_Open_NilMetrics — AC-EDGE.3/13: пока позиция не закрыта, агрегаты NULL; трейд при этом
// сохраняется в ленте (восстановимы).
func TestRecalc_Open_NilMetrics(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo)
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-o", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY)))

	require.NotNil(t, trades.byID("t-o"), "трейд открытой позиции сохраняется в ленте")
	got, _ := positions.GetPositionByID(ctx, p.ID)
	assert.Nil(t, got.EntryFillPrice, "агрегаты NULL до закрытия (AC-EDGE.3)")
	assert.Nil(t, got.ExitFillPrice)
	assert.Nil(t, got.Profit)
}

// TestRecalc_ClosedExitEmpty_NullExit — AC-EDGE.13: на закрытии при нулевом наборе выходных трейдов
// exit_fill/profit/slippage_exit остаются NULL до догона, эскалации нет.
func TestRecalc_ClosedExitEmpty_NullExit(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5)
	// только входной трейд → выходных трейдов ещё нет.
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 5, v1.Side_SIDE_BUY)))

	got, _ := positions.GetPositionByID(ctx, p.ID)
	require.NotNil(t, got.EntryFillPrice)
	assert.Nil(t, got.ExitFillPrice, "нулевой набор выходных → exit NULL (AC-EDGE.13)")
	assert.Nil(t, got.Profit)
	assert.Nil(t, got.SlippageExit)
}

// TestRecalc_LateTradeCatchup — AC-HAPPY.8: поздний трейд после закрытия (неполный выход — догон)
// пересчитывает финал задним числом; неполнота (не-сходимость с filled) эскалации НЕ подлежит.
func TestRecalc_LateTradeCatchup(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5) // filled закрывающей = 5
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 5, v1.Side_SIDE_BUY)))
	// выход исполнился 5, но трейд пришёл позже (догон): один трейд на весь объём.
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL)))

	got, _ := positions.GetPositionByID(ctx, p.ID)
	require.InEpsilon(t, 200.0, *got.ExitFillPrice, 1e-9)
	require.InEpsilon(t, (200.0-100.0)*5, *got.Profit, 1e-6, "догон считает финал по фактическому объёму выхода")
}

// ——— Рассинхрон объёмов → эскалация (task-4.4, AC-ERR.6/AC-EDGE.5) ———

// TestRecalc_VolumeMismatchEscalates — AC-ERR.6: после сходимости полноты (Σ exit == filled закрывающей)
// рассинхрон |Σвх − Σвых| > tol → догон возвращает ошибку = критическую эскалацию (не тихий реверт).
func TestRecalc_VolumeMismatchEscalates(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5) // filled закрывающей = 5
	// Открытие реально 7 (рассинхрон с закрытием 5); полнота выхода: Σ exit == filled(5) → сходится.
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 7, v1.Side_SIDE_BUY)))
	err := seg.book.ApplyTrade(ctx, tradeEvent("t-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL))
	require.Error(t, err, "рассинхрон Σвх(7)!=Σвых(5) после сходимости полноты → критическая эскалация")
}

// TestRecalc_ExitInFlight_NoEscalation — AC-EDGE.13/треб.19: пока полнота выхода не достигнута
// (Σ exit != filled закрывающей), рассинхрон эскалации НЕ подлежит (трейды в пути — ложное расхождение).
func TestRecalc_ExitInFlight_NoEscalation(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 7, 5) // filled закрывающей = 5, открытие реально 7
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 7, v1.Side_SIDE_BUY)))
	// вышло пока 3 из 5 (трейды в пути): не сходится с filled(5) → эскалации НЕТ.
	err := seg.book.ApplyTrade(ctx, tradeEvent("t-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 3, v1.Side_SIDE_SELL))
	require.NoError(t, err, "неполнота выхода → сверка откладывается, эскалации нет")
}

// ——— Per-position сериализация двух лент (task-4.5, AC-ERR.5) ———

// TestApplyOrderAndTrade_Race — AC-ERR.5: конкурентные ApplyOrderState (стрим заявок) и ApplyTrade
// (стрим сделок) по одной позиции под -race не теряют обновлений и не дедлокают. Внешних RPC под локом
// нет (DB-записи идемпотентны, порядок двух лент не влияет на консистентность).
func TestApplyOrderAndTrade_Race(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	// Открывающая заявка: opening + локальная заявка (для закрытия) на позиции одного символа.
	p := createPosition(t, positions, seg, store.PositionStatusOpening)
	seedHeld(seg, p)
	lo.addOrderFilled(p.ID, "o-open", "BUY", 5)
	posID := p.ID // захват до горутин — код стрима перезаписывает объект позиции (upsertHeld), читаем posID
	label := "robot-1:" + posID + ":BUY"

	var wg sync.WaitGroup
	// Горuтина order-стрима: подтверждает open (opening → open), как сделал бы OrderStreamHandler.
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = seg.book.ApplyOrderState(ctx, orderEvent(posID, "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 5))
	}()
	// Горuтина trade-стрима: применяет сделки входа (конкурируют с order-стримом по той же позиции).
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = seg.book.ApplyTrade(ctx, tradeEvent("t-r"+strconv.Itoa(i), "o-open", label, 100, 1, v1.Side_SIDE_BUY))
		}(i)
	}
	wg.Wait()

	got, _ := positions.GetPositionByID(ctx, posID)
	require.NotNil(t, got)
	// Позиция должна подтвердиться open (не регрессировать в opening/draft) — потерянного статуса нет.
	require.Equal(t, store.PositionStatusOpen, got.Status)
	trades := seg.book.trades.(*fakeTrades)
	var cnt int
	trades.mu.Lock()
	for _, x := range trades.trades {
		if x.PositionID == posID {
			cnt++
		}
	}
	trades.mu.Unlock()
	require.Equal(t, 4, cnt, "все сделки входа сохранены")
}

// assertErr — минимальная ошибка для эмуляции сбоя GetOrderByID (AC-ERR.4).
type assertErr struct{}

func (assertErr) Error() string { return "boom" }
