package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/trends"
	strategy "github.com/victor-diditskiy/finam-downloader/internal/trading_system/strategies/filtered_trend_v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// execID — идентификатор прогона (executionID). Захардкожен: по нему достаются сделки из trades_test_1.txt.
const execID = "707c320a-aae2-4c46-9e06-ac3de36e0281"

const tradesFile = "trades.txt"

// ============= Кастомный поставщик свечей =============

// candlesProvider реализует strategy.LatestCandlesProvider.
// ForLastDays отдаёт только первые longMA+1 склеенных свечей от начала периода
// (греющий горизонт), все последующие подаются в стратегию через SendPrice.
type candlesProvider struct {
	glued  []*store.PriceCandle
	warmup int // longMA + 1
}

func (p *candlesProvider) ForLastDays(_ context.Context, _ string, _ marketdata.TimeFrame, _ int64) ([]*store.PriceCandle, error) {
	if len(p.glued) > p.warmup {
		return p.glued[:p.warmup], nil
	}
	return p.glued, nil
}

func (p *candlesProvider) ForPreviousPeriod(_ context.Context, _ string, _ marketdata.TimeFrame, from, to time.Time) ([]*store.PriceCandle, error) {
	out := make([]*store.PriceCandle, 0, p.warmup)
	for _, candle := range p.glued {
		if candle.Datetime.Before(from) || candle.Datetime.After(to) {
			continue
		}
		out = append(out, candle)
		if len(out) == p.warmup {
			break
		}
	}
	return out, nil
}

// ============= Рекордер-мок OrderPlacer =============

type orderRecord struct {
	N      int // порядковый номер заявки (для пар «вход/выход»)
	ExecID string
	Side   v1.Side
	Symbol string
	At     time.Time
}

// recordingOrderPlacer не отправляет заявки брокеру, а записывает их в память.
// Все заявки помечаются общим execID (идентификатор прогона).
type recordingOrderPlacer struct {
	accountID string
	mu        sync.Mutex
	current   time.Time
	records   []orderRecord
	n         int
}

// setNow фиксирует datetime текущей обрабатываемой свечи — чтобы даты заявок
// соответствовали датам свечей (M1), а не системному времени.
func (m *recordingOrderPlacer) setNow(t time.Time) {
	m.mu.Lock()
	m.current = t
	m.mu.Unlock()
}

func (m *recordingOrderPlacer) now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

func (m *recordingOrderPlacer) PlaceOrder(_ context.Context, side v1.Side, symbol string, _ int) (*orders.Order, *orders.OrderState, error) {
	m.mu.Lock()
	m.n++
	rec := orderRecord{N: m.n, ExecID: execID, Side: side, Symbol: symbol, At: m.current}
	m.records = append(m.records, rec)
	m.mu.Unlock()

	return &orders.Order{Side: side, Symbol: symbol, Comment: execID},
		&orders.OrderState{ExecId: execID, TransactAt: timestamppb.New(rec.At)},
		nil
}

// PlaceOrderWithComment — та же запись, что PlaceOrder, но с явной меткой и десятичным размером
// (t-34 §10: дробные лоты). Потребление filtered_trend_v1 не меняется.
func (m *recordingOrderPlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, _ decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	if err := m.ValidateAccount(accountID); err != nil {
		return nil, nil, err
	}
	m.mu.Lock()
	m.n++
	rec := orderRecord{N: m.n, ExecID: execID, Side: side, Symbol: symbol, At: m.current}
	m.records = append(m.records, rec)
	m.mu.Unlock()

	return &orders.Order{Side: side, Symbol: symbol, Comment: comment},
		&orders.OrderState{ExecId: execID, TransactAt: timestamppb.New(rec.At)},
		nil
}

// GetOrders — стаб (восстановление через comment в скоупе живого робота, треб. 26a; в
// filtered_trend_v1 не используется). Обеспечивает реализацию расширенного OrderPlacer.
func (m *recordingOrderPlacer) GetOrders(_ context.Context, _ string) (*orders.OrdersResponse, error) {
	return nil, nil
}

// takeRecords возвращает и очищает записанные заявки.
func (m *recordingOrderPlacer) takeRecords() []orderRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	recs := m.records
	m.records = nil
	return recs
}

// ============= Прогон на исторических данных =============

func runBacktest(ctx context.Context, glued []*store.PriceCandle, instrumentType string, shortMA, longMA int) []orderRecord {
	warmup := longMA + 1
	candles := &candlesProvider{glued: glued, warmup: warmup}
	placer := &recordingOrderPlacer{}

	s := strategy.NewFilteredTrendV1(candles, placer, instrumentType, shortMA, longMA)

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- s.Run(runCtx) }()

	// Подаём склеенные свечи (все, кроме греющего горизонта longMA+1) как «живые» бары.
	for _, candle := range glued[warmup:] {
		placer.setNow(candle.Datetime)
		s.SendPrice(runCtx, candle)
	}

	// Останавливаем Run. Since SendPrice блокируется до приёма бара Run'ом, к этому моменту
	// последний бар уже получен; ожидаем завершения обработки через done.
	cancel()
	<-done

	return placer.takeRecords()
}

func main() {
	ctx := context.Background()
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	filteredTrendV1TS := c.MustResolve("filteredTrendV1TS").(*trends.FilteredTrendV1TS)
	config := filteredTrendV1TS.GetConfig().(*trading_system.FilteredTrendV1Config)

	from := *config.DateFrom
	to := *config.DateTo

	log.Printf("Период: %s - %s", from.Format("2006-01-02"), to.Format("2006-01-02"))

	gluedPriceCache := cache.NewGluedPriceCachePool(
		ctx,
		c.PriceCandleStore(),
		c.SecuritiesStore(),
		gluer.New(),
		from,
		to,
	)

	glued, err := gluedPriceCache.Get(ctx, config.InstrumentType, from, to)
	if err != nil {
		log.Fatalf("Ошибка получения склеенных цен: %v", err)
	}
	if len(glued) == 0 {
		log.Fatal("Нет склеенных цен за указанный период")
	}
	log.Printf("Склеенных свечей получено: %d", len(glued))

	shortMA := *config.ShortMAPeriod
	longMA := *config.LongMAPeriod

	records := runBacktest(ctx, glued, config.InstrumentType, shortMA, longMA)
	log.Printf("Всего заявок размещено: %d", len(records))

	trades := buildTrades(records)
	log.Printf("Сделок сформировано: %d", len(trades))

	if err := writeTrades(tradesFile, trades); err != nil {
		log.Fatalf("Ошибка записи сделок: %v", err)
	}
	log.Printf("Сделки сохранены в %s", tradesFile)

	// Достаём сделки по executionID и сравниваем даты входа/выхода
	retrieved, err := readTradesByExecID(tradesFile, execID)
	if err != nil {
		log.Fatalf("Ошибка чтения сделок: %v", err)
	}
	ok := compareEntryExit(retrieved)

	if ok {
		fmt.Printf("\n✅ %d сделок, даты входа/выхода корректны (найдены по executionID=%s)\n", len(retrieved), execID)
	} else {
		fmt.Printf("\n⚠️ Обнаружены нарушения в %s (executionID=%s)\n", tradesFile, execID)
	}
}

// ============= Формирование сделок =============

// Trade — пара «вход/выход»: заявка открытия и заявка закрытия позиции.
type Trade struct {
	N         int
	ExecID    string
	Symbol    string
	EntrySide v1.Side
	EntryAt   time.Time
	ExitSide  v1.Side
	ExitAt    time.Time
}

// buildTrades из строго чередующихся заявок open/close стратегии
// (open1, close1, open2, close2, ...) формирует пары «вход/выход».
func buildTrades(records []orderRecord) []Trade {
	var trades []Trade
	for i := 0; i+1 < len(records); i += 2 {
		open, close_ := records[i], records[i+1]
		trades = append(trades, Trade{
			N:         open.N,
			ExecID:    open.ExecID,
			Symbol:    open.Symbol,
			EntrySide: open.Side,
			EntryAt:   open.At,
			ExitSide:  close_.Side,
			ExitAt:    close_.At,
		})
	}
	return trades
}

// ============= Запись/чтение trades_test_1.txt =============

func writeTrades(path string, trades []Trade) error {
	var sb strings.Builder
	sb.WriteString("execID\t\t\t\t\t\t\t\t\t\tentry_order\tentry_date\t\t\t\t\tentry_side\texit_order\texit_date\texit_side\tsymbol\n")
	for _, t := range trades {
		fmt.Fprintf(&sb, "%s\t%d\t\t\t%s\t%s\t\t%d\t\t%s\t%s\t%s\n",
			t.ExecID,
			t.N, t.EntryAt.Format(time.RFC3339), sideName(t.EntrySide),
			t.N+1, t.ExitAt.Format(time.RFC3339), sideName(t.ExitSide),
			t.Symbol,
		)
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

// readTradesByExecID читает trades_test_1.txt и возвращает строки, у которых executionID == execID.
func readTradesByExecID(path, execID string) ([]Trade, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var trades []Trade
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			first = false
			continue // заголовок
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 8 || fields[0] != execID {
			continue
		}
		var t Trade
		t.ExecID = fields[0]
		t.EntryAt, _ = time.Parse(time.RFC3339, fields[2])
		t.EntrySide = parseSide(fields[3])
		t.ExitAt, _ = time.Parse(time.RFC3339, fields[5])
		t.ExitSide = parseSide(fields[6])
		t.Symbol = fields[7]
		trades = append(trades, t)
	}
	return trades, scanner.Err()
}

// compareEntryExit сверяет даты входа/выхода по каждой сделке.
func compareEntryExit(trades []Trade) bool {
	ok := true
	for i, t := range trades {
		switch {
		case !t.ExitAt.After(t.EntryAt):
			log.Printf("⚠️ Сделка %d execID=%s symbol=%s: выход (%s) не позже входа (%s)",
				i, t.ExecID, t.Symbol, t.ExitAt.Format(time.RFC3339), t.EntryAt.Format(time.RFC3339))
			ok = false
		case t.ExitSide == t.EntrySide:
			log.Printf("⚠️ Сделка execID=%s symbol=%s: сторона закрытия %s не противоположна открытию %s",
				t.ExecID, t.Symbol, sideName(t.ExitSide), sideName(t.EntrySide))
			ok = false
		default:
			log.Printf("✅ execID=%s %s: вход %s (%s), выход %s (%s)",
				t.ExecID, t.Symbol,
				t.EntryAt.Format(time.RFC3339), sideName(t.EntrySide),
				t.ExitAt.Format(time.RFC3339), sideName(t.ExitSide))
		}
	}
	return ok
}

func sideName(s v1.Side) string {
	if s == v1.Side_SIDE_BUY {
		return "BUY"
	}
	return "SELL"
}

func parseSide(s string) v1.Side {
	if s == "BUY" {
		return v1.Side_SIDE_BUY
	}
	return v1.Side_SIDE_SELL
}

func (p *recordingOrderPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}
