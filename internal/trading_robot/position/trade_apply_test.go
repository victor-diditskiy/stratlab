// trade_apply_test.go — юнит-тесты трейд-ленты (t-34 phase-4): атрибуция (task-4.1), сохранение и
// классификация (task-4.2), пересчёт агрегатов и рассинхрон (task-4.3/4.4), per-position сериализация
// двух лент (task-4.5). Против фейков (fakePositions/fakeLocalOrders/fakeTrades), без БД.
package position

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// tradeEvent строит событие сделки (comms-метка robotID:positionID:side; orderID — биржевой id заявки).
func tradeEvent(tradeID, orderID, comment string, price, size float64, side v1.Side) *events.TradeEvent {
	return &events.TradeEvent{AccountID: "account-1",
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

// TestApplyTrade_AttributeByOrderID: конфликт comment/local отклоняется; без comment local attribution работает.
func TestApplyTrade_AttributeByOrderID(t *testing.T) {
	seg, positions := newTestBookRisk(nil)
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo)
	lo.addAttrOrder(p.ID, "o-open", "BUY", "robot-1", 5)

	require.ErrorIs(t, seg.book.ApplyTrade(ctx, tradeEvent("t-1", "o-open", "robot-1:chuzhoy:BUY", 100, 2, v1.Side_SIDE_BUY)), types.ErrIdentityConflict)
	require.Nil(t, trades.byID("t-1"), "конфликт не создаёт financial fact")
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-1", "o-open", "", 100, 2, v1.Side_SIDE_BUY)))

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

// TestApplyTrade_AttributeLoopbackOnErr: lookup outage возвращается без fallback и записи трейда.
func TestApplyTrade_AttributeLoopbackOnErr(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	trades := seg.book.trades.(*fakeTrades)
	ctx := context.Background()

	p := seedOpenPosition(t, positions, lo)
	lo.fail = assertErr{} // сбой GetOrderByID

	err := seg.book.ApplyTrade(ctx, tradeEvent("t-3", "o-unknown", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY))
	require.ErrorIs(t, err, lo.fail)
	require.Nil(t, trades.byID("t-3"), "lookup outage не разрешает fallback по метке")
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

// TestRecalc_PerTradeDataRetained_AggregateOnly — AC-EDGE.2: per-trade данные (индивидуальные цены/объёмы)
// сохраняются в трейд-ленте ТОЛЬКО для справки; проскальзывание считается единственным агрегатом позиции
// (|VWAP входа − signal|), а НЕ суммой per-trade |fill − signal|. Сигнальная разница: агрегат 0.6 vs per-trade 3.0.
func TestRecalc_PerTradeDataRetained_AggregateOnly(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5) // signal entry = 100
	// Два трейда входа ПО РАЗНЫМ ценам + один выход → VWAP входа = (100·2 + 101·3)/5 = 100.6.
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-p1", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-p2", "o-open", "robot-1:"+p.ID+":BUY", 101, 3, v1.Side_SIDE_BUY)))
	require.NoError(t, seg.book.ApplyTrade(ctx, tradeEvent("t-p3", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL)))

	// per-trade данные сохранены в finam_trades (индивидуальные цены/объёмы).
	trades := seg.book.trades.(*fakeTrades)
	require.Len(t, trades.trades, 3, "три сделки сохранены с индивидуальными данными")

	// Единственный показатель проскальзывания — АГРЕГАТ позиции (VWAP), не сумма per-trade.
	got, _ := positions.GetPositionByID(ctx, p.ID)
	require.NotNil(t, got.SlippageEntry)
	require.InEpsilon(t, 0.6, *got.SlippageEntry, 1e-6,
		"агрегат |VWAP(100.6) − signal(100)| = 0.6, а НЕ per-trade (|100−100|·2+|101−100|·3 = 3.0)")
	require.InEpsilon(t, 100.6, *got.EntryFillPrice, 1e-9)
}

// TestRecalc_ClosedNoTrades_NullMetrics — AC-EDGE.4: пересчёт на ПУСТОМ наборе трейдов (аналог draft→failed
// без единого филла, оказавшийся закрытой позицией) — корректный вход: производные остаются NULL, ошибок
// и делений-на-ноль нет (vwap empty → has=false → стороны NULL).
func TestRecalc_ClosedNoTrades_NullMetrics(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	ctx := context.Background()

	p := seedClosedPosition(t, positions, lo, 5, 5)
	// Ни одного трейда; прямой пересчёт точки (а) — пустой набор.
	_, err := seg.recalcPosition(ctx, p.ID, true)
	require.NoError(t, err, "пустой набор трейдов — корректный вход, ошибки/деления-на-ноль нет")

	got, _ := positions.GetPositionByID(ctx, p.ID)
	require.Nil(t, got.EntryFillPrice, "нет входных трейдов → entry_fill NULL")
	require.Nil(t, got.ExitFillPrice)
	require.Nil(t, got.Profit, "profit не вычисляется на пустом наборе")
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

// ——— Эскалация фазы 8: гибрид AC-ERR.1/AC-ERR.6 (task-8.1) ———

// TestApplyTrade_PersistFail_TriggersFatalStop — AC-ERR.1/8.1: после bounded-ретрая персист трейда не удался
// → срабатывает (1) readiness-колбэк SetOnCriticalTrade и (2) РЕАЛЬНЫЙ стоп SetOnFatalPersist (стоп-колбэк
// вызван), ApplyTrade возвращает ошибку. Бюджет ретрая сводим к 1 попытке для скорости.
func TestApplyTrade_PersistFail_TriggersFatalStop(t *testing.T) {
	seg, positions := newTestBook()
	book := seg.book
	fatalCalled, critCalled := false, false
	book.SetOnCriticalTrade(func(error) { critCalled = true })
	book.SetOnFatalPersist(func(error) { fatalCalled = true })
	book.SetTradeRecoveryBudget(1, time.Millisecond, time.Millisecond) // без ретрая — детерминированный immediate-сбой

	trades := book.trades.(*fakeTrades)
	trades.fail = assertErr{} // флап БД персиста (AC-ERR.1)

	ctx := context.Background()
	p := seedOpenPosition(t, positions, nil) // атрибуция по метке (open-позиция)
	err := book.ApplyTrade(ctx, tradeEvent("t-1", "o-open", "robot-1:"+p.ID+":BUY", 100, 1, v1.Side_SIDE_BUY))
	require.Error(t, err, "фатальный сбой персиста → критическая ошибка")
	require.True(t, critCalled, "readiness-колбэк SetOnCriticalTrade вызван (деградация TradeLensOK)")
	require.True(t, fatalCalled, "стоп-колбэк SetOnFatalPersist вызван (AC-ERR.1: реальный стоп процесса)")
}

// TestRecalc_VolumeMismatch_NoFatalStop — AC-ERR.6/8.1: рассинхрон объёмов после сходимости → только
// readiness-деградация (SetOnCriticalTrade), РЕАЛЬНОГО стопа НЕТ (SetOnFatalPersist НЕ вызывается).
// Проверяет гибридную разводку: mismatch не останавливает процесс, в отличие от фатального персиста.
func TestRecalc_VolumeMismatch_NoFatalStop(t *testing.T) {
	seg, positions := newTestBook()
	lo := seg.book.localOrders.(*fakeLocalOrders)
	book := seg.book
	fatalCalled, critCalled := false, false
	book.SetOnCriticalTrade(func(error) { critCalled = true })
	book.SetOnFatalPersist(func(error) { fatalCalled = true })

	ctx := context.Background()
	p := seedClosedPosition(t, positions, lo, 5, 5) // реальное открытие 7 vs закрытие 5 → рассинхрон
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("t-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 7, v1.Side_SIDE_BUY)))
	err := book.ApplyTrade(ctx, tradeEvent("t-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL))
	require.Error(t, err, "рассинхрон Σвх(7)!=Σвых(5) → эскалация (readiness)")
	require.True(t, critCalled, "readiness-колбэк SetOnCriticalTrade вызван (AC-ERR.6)")
	require.False(t, fatalCalled, "стоп-колбэк SetOnFatalPersist НЕ вызван — AC-ERR.6 только деградирует readiness")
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

// Счётчики покрывают derived/health side effects, не только итоговое значение metrics.
type t63R12LensSpy struct {
	nopTradeLens
	calls int
}

func (s *t63R12LensSpy) TradeUnclassified(string, int)                                 { s.calls++ }
func (s *t63R12LensSpy) TradeQualityObserve(string, string, float64, float64, float64) { s.calls++ }
func (s *t63R12LensSpy) TradePartialEntrySet(string, bool)                             { s.calls++ }
func (s *t63R12LensSpy) TradeUnconvergedSet(string, bool)                              { s.calls++ }
func (s *t63R12LensSpy) TradeVolumeMismatch(string)                                    { s.calls++ }
func (s *t63R12LensSpy) TradePersistFail(string)                                       { s.calls++ }

type t63R12DerivedReads struct {
	tradesStore
	reads int
}

func (s *t63R12DerivedReads) FindByPositionID(ctx context.Context, id string) ([]*store.FinamTrade, error) {
	s.reads++
	return s.tradesStore.FindByPositionID(ctx, id)
}

type t63R12DerivedWrites struct {
	positionStore
	writes int
}

func (s *t63R12DerivedWrites) UpdatePositionMetrics(ctx context.Context, id string, m store.PositionMetrics) error {
	s.writes++
	return s.positionStore.UpdatePositionMetrics(ctx, id, m)
}

func t63R12UnknownEffects(t *testing.T) {
	for _, emptyExec := range []bool{false, true} {
		raw := "unknown-X"
		for _, candidate := range []bool{false, true} {
			name := fmt.Sprintf("empty_exec_%t_candidate_%t", emptyExec, candidate)
			t.Run(name, func(t *testing.T) {
				dsn, robot, a, b, _ := t63R12LegacyFixture(t, raw, false, emptyExec, candidate)
				book, db := t63R11Book(t, dsn)
				ctx := context.Background()
				identity := store.NewOrderIdentityStore(db)
				ordersStore := store.NewOrderStore(db)
				_, err := db.Exec(`UPDATE finam_positions SET status='closed' WHERE id=$1`, a)
				require.NoError(t, err)
				before := t63R11PositionSource(t, db)
				reads := &t63R12DerivedReads{tradesStore: book.trades}
				writes := &t63R12DerivedWrites{positionStore: book.positions}
				metrics := &t63R12LensSpy{}
				book.trades = reads
				book.positions = writes
				book.SetTradeLensMetrics(metrics)
				health, fatal := 0, 0
				book.SetOnTradeLensHealthy(func() { health++ })
				book.SetOnCriticalTrade(func(error) { fatal++ })
				book.SetOnFatalPersist(func(error) { fatal++ })
				pairs := [][2]string{{"Y", raw}, {raw, "Z"}}
				for _, pair := range pairs {
					// NULL/empty exec не разрешает угадать тип source raw даже при готовом typed candidate.
					_, err = identity.LookupKnownOrder(ctx, "1993176", pair[0], pair[1])
					require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
					_, err = identity.RecordEvidence(ctx, store.OrderEvidence{AccountID: "1993176", OrderID: pair[0], ExecID: pair[1], RobotID: &robot, PositionID: a, Symbol: "X", Side: "BUY"})
					require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
					_, _, err = ordersStore.CreateOrderRef(ctx, "1993176", &store.FinamOrder{OrderID: pair[0], ExecID: pair[1], RobotID: &robot, PositionID: a, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(2)})
					require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
					// Order-state no longer consumes ExecId here. Its O-only and attribution behavior is
					// covered by T-74 PositionBook tests; this legacy matrix remains scoped to store/trade guards.
					require.Equal(t, before, t63R11PositionSource(t, db))
				}
				for _, comment := range []string{"", robot + ":" + a + ":BUY"} {
					ev := tradeEvent(uuid.NewString(), raw, comment, 100, 1, v1.Side_SIDE_BUY)
					ev.AccountID = "1993176"
					ev.Symbol = "X"
					err = book.ApplyTrade(ctx, ev)
					require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
					require.Equal(t, before, t63R11PositionSource(t, db))
				}
				require.Empty(t, book.segments, "refusal не создаёт segment и gates")
				_, err = book.Segment(robot).recalcPosition(ctx, a, true)
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				require.Zero(t, reads.reads)
				require.Zero(t, writes.writes)
				require.Zero(t, metrics.calls)
				require.Zero(t, health)
				require.Zero(t, fatal)
				require.Equal(t, before, t63R11PositionSource(t, db))
				// Независимая closed позиция без unknown проходит тот же recalc, включая UPDATE/health.
				_, err = db.Exec(`UPDATE finam_positions SET status='closed' WHERE id=$1`, b)
				require.NoError(t, err)
				_, err = book.Segment(robot).recalcPosition(ctx, b, false)
				require.NoError(t, err)
				require.Equal(t, 1, reads.reads)
				require.Equal(t, 1, writes.writes)
				require.Positive(t, metrics.calls)
				require.Equal(t, 1, health)
				require.Zero(t, fatal)
			})
		}
	}
}

type t63R14RetryTrades struct {
	tradesStore
	attempts int
	failures int
}

func (s *t63R14RetryTrades) InsertOutcome(ctx context.Context, trade *store.FinamTrade) (store.TradeInsertOutcome, error) {
	s.attempts++
	if s.attempts <= s.failures {
		return 0, assertErr{}
	}
	return s.tradesStore.InsertOutcome(ctx, trade)
}
func TestT65_Trade_RetryCancellationExhaustionAndCallbacks(t *testing.T) {
	cases := []struct {
		name string
		mode string
	}{
		{name: "retry-success-and-replay", mode: "success"},
		{name: "AC-ERR-007", mode: "exhaustion"},
		{name: "AC-ERR-006", mode: "cancel"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seg, positions := newTestBook()
			book := seg.book
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p := seedClosedPosition(t, positions, book.localOrders.(*fakeLocalOrders), 1, 0)
			raw := book.trades.(*fakeTrades)
			reads := &t63R12DerivedReads{tradesStore: raw}
			scripted := &t63R14RetryTrades{tradesStore: reads, failures: 1}
			if tc.mode == "exhaustion" {
				scripted.failures = 3
			}
			book.SetTradeStore(scripted)
			book.SetTradeRecoveryBudget(3, 10*time.Millisecond, 15*time.Millisecond)
			critical, fatal := 0, 0
			callbackLockProbe := func() {
				unlock := book.lockPosition(p.ID)
				unlock()
			}
			book.SetOnCriticalTrade(func(error) { callbackLockProbe(); critical++ })
			book.SetOnFatalPersist(func(error) { callbackLockProbe(); fatal++; cancel() })
			waits := make(chan time.Duration, 1)
			release := make(chan struct{})
			book.tradePersistWait = func(ctx context.Context, d time.Duration) error {
				waits <- d
				select {
				case <-release:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			ev := tradeEvent("retry-trade", "o-open", "robot-1:"+p.ID+":BUY", 100, 1, v1.Side_SIDE_BUY)
			done := make(chan error, 1)
			go func() { done <- book.ApplyTrade(ctx, ev) }()
			select {
			case d := <-waits:
				require.Equal(t, 10*time.Millisecond, d)
			case <-time.After(time.Second):
				t.Fatal("не достигнут retry wait")
			}
			require.Equal(t, 1, scripted.attempts)
			if tc.mode == "cancel" {
				cancel()
			} else {
				release <- struct{}{}
				if tc.mode == "exhaustion" {
					select {
					case d := <-waits:
						require.Equal(t, 15*time.Millisecond, d)
					case <-time.After(time.Second):
						t.Fatal("не достигнут второй retry")
					}
					require.Equal(t, 2, scripted.attempts)
					release <- struct{}{}
				}
			}
			var err error
			select {
			case err = <-done:
			case <-time.After(time.Second):
				t.Fatal("ApplyTrade не завершён")
			}
			switch tc.mode {
			case "success":
				require.NoError(t, err)
				require.Equal(t, 2, scripted.attempts)
				require.Len(t, raw.trades, 1)
				require.Equal(t, 1, reads.reads)
				before := t63R11Memory(t, book)
				require.NoError(t, book.ApplyTrade(ctx, ev))
				require.Equal(t, before, t63R11Memory(t, book))
				require.Len(t, raw.trades, 1)
				require.Equal(t, 1, reads.reads)
				require.NoError(t, ctx.Err())
				require.Zero(t, critical)
				require.Zero(t, fatal)
			case "exhaustion":
				require.Error(t, err)
				require.Equal(t, 3, scripted.attempts)
				require.Empty(t, raw.trades)
				require.Zero(t, reads.reads)
				require.Equal(t, 1, critical)
				require.Equal(t, 1, fatal)
				require.ErrorIs(t, ctx.Err(), context.Canceled)
			case "cancel":
				require.ErrorIs(t, err, context.Canceled)
				require.Equal(t, 1, scripted.attempts)
				require.Empty(t, raw.trades)
				require.Zero(t, reads.reads)
				require.Zero(t, critical)
				require.Zero(t, fatal)
			}
		})
	}
}

type t65RefusalTrades struct {
	tradesStore
	err   error
	calls int
}

func (s *t65RefusalTrades) InsertOutcome(context.Context, *store.FinamTrade) (store.TradeInsertOutcome, error) {
	s.calls++
	return 0, s.err
}

func TestT65_Trade_NonRetriableRefusalsDoNotEscalateOrCreateSegment(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "content", err: &types.ContentConflictError{Entity: "trade"}},
		{name: "identity", err: &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "trade identity differs"}},
		{name: "legacy", err: types.ErrLegacyIdentityUnresolved},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			positions := newFakePositions()
			localOrders := newFakeLocalOrders()
			book := NewPositionBook("account-1", positions, localOrders, newFakeOrders(), testRisk(), nil, zap.NewNop())
			baseTrades := newFakeTrades()
			refusal := &t65RefusalTrades{tradesStore: baseTrades, err: tc.err}
			book.SetTradeStore(refusal)
			book.SetTradeRecoveryBudget(3, time.Nanosecond, time.Nanosecond)
			p := &store.FinamPosition{RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen, Exchange: "finam"}
			require.NoError(t, positions.CreatePosition(context.Background(), p))
			localOrders.addAttrOrder(p.ID, "o-open", "BUY", p.RobotID, 5)
			waits, critical, fatal := 0, 0, 0
			book.tradePersistWait = func(context.Context, time.Duration) error { waits++; return nil }
			book.SetOnCriticalTrade(func(error) { critical++ })
			book.SetOnFatalPersist(func(error) { fatal++ })

			err := book.ApplyTrade(context.Background(), tradeEvent("t65-refusal", "o-open", "", 100, 1, v1.Side_SIDE_BUY))
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, 1, refusal.calls)
			require.Zero(t, waits)
			require.Zero(t, critical)
			require.Zero(t, fatal)
			require.Nil(t, baseTrades.byID("t65-refusal"))
			book.mu.Lock()
			segmentCount := len(book.segments)
			book.mu.Unlock()
			require.Zero(t, segmentCount, "identity refusal must not create a segment")
		})
	}
}

func TestT65_Trade_CloseProgressesDuringRetryAndRetryReadsClosedPosition(t *testing.T) {
	seg, positions := newTestBook()
	book := seg.book
	lo := book.localOrders.(*fakeLocalOrders)
	p := seedOpenPosition(t, positions, lo)
	size := decimal.NewFromInt(5)
	positions.mu.Lock()
	positions.pos[p.ID].Size = &size
	positions.mu.Unlock()
	lo.addOrderFilled(p.ID, "o-open", "BUY", 5)
	lo.addOrder(p.ID, "o-x", "SELL")

	raw := book.trades.(*fakeTrades)
	_, err := raw.InsertOutcome(context.Background(), &store.FinamTrade{
		AccountID: "account-1", TradeID: "t65-exit", OrderID: "o-x", PositionID: p.ID,
		RobotID: ptrStr(p.RobotID), Symbol: p.Symbol, Side: "SELL", Price: 200,
		Size: decimal.NewFromInt(5), TransactAt: time.Now().UTC(),
	})
	require.NoError(t, err)
	scripted := &t63R14RetryTrades{tradesStore: raw, failures: 1}
	book.SetTradeStore(scripted)
	book.SetTradeRecoveryBudget(2, time.Millisecond, time.Millisecond)
	waiting := make(chan struct{})
	release := make(chan struct{})
	book.tradePersistWait = func(ctx context.Context, _ time.Duration) error {
		close(waiting)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	tradeDone := make(chan error, 1)
	go func() {
		tradeDone <- book.ApplyTrade(context.Background(), tradeEvent("t65-retry", "o-open", "robot-1:"+p.ID+":BUY", 100, 5, v1.Side_SIDE_BUY))
	}()
	select {
	case <-waiting:
	case <-time.After(time.Second):
		t.Fatal("trade apply did not reach retry wait")
	}

	closeDone := make(chan error, 1)
	go func() {
		closeDone <- book.ApplyOrderState(context.Background(), orderEvent(p.ID, "SELL", orders.OrderStatus_ORDER_STATUS_FILLED, 5))
	}()
	select {
	case err := <-closeDone:
		require.NoError(t, err)
	case <-time.After(time.Second):
		close(release)
		t.Fatal("live close was blocked by trade retry backoff")
	}
	closed, err := positions.GetPositionByID(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, closed.Status)

	close(release)
	select {
	case err := <-tradeDone:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("trade retry did not finish after backoff release")
	}
	require.Equal(t, 2, scripted.attempts)
	require.NotNil(t, raw.byID("t65-retry"))
	finalPosition := positions.get(p.ID)
	require.Equal(t, store.PositionStatusClosed, finalPosition.Status)
	require.NotNil(t, finalPosition.EntryFillPrice)
	require.Equal(t, 100.0, *finalPosition.EntryFillPrice)
	require.NotNil(t, finalPosition.ExitFillPrice)
	require.Equal(t, 200.0, *finalPosition.ExitFillPrice)
	require.NotNil(t, finalPosition.Profit)
	require.Equal(t, 500.0, *finalPosition.Profit)
}
