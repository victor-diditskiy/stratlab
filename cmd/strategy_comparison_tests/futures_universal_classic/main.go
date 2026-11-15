package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/strategies/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	classicbacktest "github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/genproto/googleapis/type/interval"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// execID — идентификатор прогона (executionID). По нему достаются сделки из trades_test_1.txt.
const execID = "5e80f55e-a524-40a2-a7a8-40eea1f9df3e"

const tradesFile = "trades.txt"

// ============= Рекордер сигналов стратегии (вместо мока OrderPlacer) =============

// orderRecord — заявка-сигнал стратегии (открытие или закрытие), записанная в память.
type orderRecord struct {
	N      int // порядковый номер (для пар «вход/выход»)
	Intent events.Intent
	ExecID string
	Side   v1.Side
	Symbol string
	At     time.Time
}

// signalRecorder подписывается на strategy.signal и записывает интенты стратегии
// (вместо прямого вызова OrderPlacer — треб. 24a: харнесс слушает шину). Момент заявки
// фиксируется по текущей обрабатываемой свече (setNow), как раньше у recordingOrderPlacer.
type signalRecorder struct {
	mu      sync.Mutex
	current time.Time
	records []orderRecord
	n       int
}

func (m *signalRecorder) setNow(t time.Time) {
	m.mu.Lock()
	m.current = t
	m.mu.Unlock()
}

// handle — подписчик strategy.signal (запускается шиной синхронно внутри Publish).
func (m *signalRecorder) handle(_ context.Context, ev events.Event) error {
	sig, ok := ev.(*events.StrategySignal)
	if !ok {
		return nil
	}
	m.mu.Lock()
	m.n++
	m.records = append(m.records, orderRecord{
		N: m.n, Intent: sig.Intent, ExecID: execID,
		Side: sig.Side, Symbol: sig.Symbol, At: m.current,
	})
	m.mu.Unlock()
	return nil
}

func (m *signalRecorder) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.n
}

func (m *signalRecorder) takeRecords() []orderRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	recs := m.records
	m.records = nil
	return recs
}

// ============= Stub расписания для харнесса =============

// alwaysTradingSched — реализация universal_classic.scheduleProvider для прогона на истории:
// считает, что торги есть в любой следующий день (сессия OPEN покрывает произвольное будущее),
// чтобы раннее закрытие перед неторговым днём не вмешивалось в бектест (нет реального gRPC).
type alwaysTradingSched struct{}

func (alwaysTradingSched) GetSchedule(_ context.Context, _ string) (*assets.ScheduleResponse, error) {
	return &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{{
			Type: "OPEN",
			Interval: &interval.Interval{
				StartTime: timestamppb.New(time.Unix(0, 0)),
				EndTime:   timestamppb.New(time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)),
			},
		}},
	}, nil
}

// ============= Прогон на исторических данных =============

func runBacktest(ctx context.Context, glued []*store.PriceCandle, config *trading_system.FuturesUniversalClassicConfig, warmup int, securities store.SecuritiesStoreInterface) []orderRecord {
	encCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		MessageKey:     "message",
		CallerKey:      "caller",
		StacktraceKey:  "stacktrace",
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encCfg)

	// Мультивывод: stdout
	sync := zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout))

	core := zapcore.NewCore(encoder, sync, zapcore.InfoLevel)
	logger := zap.New(core, zap.AddCaller())
	// Nop-логгер: stdout занят выводом сделок/сравнения; стратегия и шина логируют на debug,
	// для харнесса они не нужны.
	bus := events.NewInMemoryBus(logger)
	strategy, err := universal_classic.NewFuturesUniversalClassic(bus, securities, alwaysTradingSched{}, config, "robot-1", "robot-1", "run-1", logger)
	if err != nil {
		logger.Fatal("failed to create strategy", zap.Error(err))
	}

	rec := &signalRecorder{}
	_, _ = bus.Subscribe(events.TopicStrategySignal, rec.handle)

	// Греющий горизонт (warmup свечей) — как раньше поднимал getHistory движка.
	hist := &engine.PriceHistory{Map: make(map[string]*store.PriceCandle)}
	for _, c := range glued[:min(warmup, len(glued))] {
		hist.Slice = append(hist.Slice, c)
		hist.Map[c.Datetime.Format(time.RFC3339)] = c
	}

	// Харнесс ведёт позицию сам (аналог PositionManager в проде): по IntentOpen открывает,
	// по IntentClose закрывает. Сторона позиции берётся из опубликованного сигнала.
	var pos *store.FinamPosition
	for _, candle := range glued[min(warmup, len(glued)):] {
		rec.setNow(candle.Datetime)
		hist.Slice = append(hist.Slice, candle)
		hist.Map[candle.Datetime.Format(time.RFC3339)] = candle

		before := rec.count()
		_ = strategy.HandleCandle(ctx, hist, candle, pos, false)
		for _, r := range rec.records[before:] {
			switch r.Intent {
			case events.IntentOpen:
				pos = &store.FinamPosition{Side: sideName(r.Side), Status: store.PositionStatusOpen}
			case events.IntentClose:
				pos = nil
			}
		}
	}

	return rec.takeRecords()
}

func main() {
	ctx := context.Background()
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	futuresUniversalClassicTS := c.MustResolve("futuresUniversalClassicTS").(*classicbacktest.FuturesUniversalClassicTS)
	config := futuresUniversalClassicTS.GetConfig().(*trading_system.FuturesUniversalClassicConfig)
	dealStore := c.DealStore()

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

	records := runBacktest(ctx, glued, config, 30, c.SecuritiesStore())
	log.Printf("Всего заявок размещено: %d", len(records))

	trades := buildTrades(records)
	log.Printf("Сделок сформировано: %d", len(trades))

	if err := writeTrades(tradesFile, trades); err != nil {
		log.Fatalf("Ошибка записи сделок: %v", err)
	}
	log.Printf("Сделки сохранены в %s", tradesFile)

	deals, err := dealStore.FindBy(ctx, store.DealFilter{ExecutionID: execID})
	if err != nil {
		log.Fatalf("ошибка получения сделок: %v", err)
	}

	// Сверяем сделки из БД (бектест) со сделками быстрого прогона стратегии
	// по датам/времени входа и выхода.
	ok := compareDealsToTrades(deals, trades)

	if ok {
		fmt.Printf("\n✅ %d сделок из БД совпали с бектестом по датам входа/выхода (executionID=%s)\n", len(deals), execID)
	} else {
		fmt.Printf("\n⚠️ Обнаружены расхождения между сделками БД и бектеста (executionID=%s)\n", execID)
	}
}

// ============= Формирование сделок =============

// Trade — пара «вход/выход»: заявка открытия и заявка закрытия позиции.
type Trade struct {
	N         int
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
			Symbol:    open.Symbol,
			EntrySide: open.Side,
			EntryAt:   open.At,
			ExitSide:  close_.Side,
			ExitAt:    close_.At,
		})
	}
	return trades
}

// ============= Сравнение сделок =============

// dealTimeKey нормализует момент времени для сравнения: приводит к UTC and
// отсекает субсекунды, т.к. в БД даты могут храниться с таймзоной/дробной
// частью, а в бектесте берутся из меток свечей (M1).
func dealTimeKey(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}

// dealsEqual совпадает ли сделка из БД бектеста (d) с торговой парой быстрого
// прогона стратегии (t) по дате/времени входа и выхода.
func dealsEqual(d *store.Deal, t Trade) bool {
	res := (dealTimeKey(d.InDate) == dealTimeKey(t.EntryAt) || dealTimeKey(d.InDate) == dealTimeKey(t.EntryAt.Add(time.Minute))) && (dealTimeKey(d.OutDate) == dealTimeKey(t.ExitAt) || dealTimeKey(d.OutDate) == dealTimeKey(t.ExitAt.Add(time.Minute)))
	return res
}

// compareDealsToTrades проходит по всем сделкам бектеста (deals) и проверяет,
// что в trades (быстрый прогон стратегии) есть сделка с теми же датами входа
// и выхода. Возвращает true, если все сделки совпали.
func compareDealsToTrades(deals []*store.Deal, trades []Trade) bool {
	ok := true
	for i, d := range deals {
		matched := -1
		for j, t := range trades {
			if dealsEqual(d, t) {
				matched = j
				break
			}
		}

		if matched == -1 {
			ok = false
			log.Printf("⚠️ Сделка %d execID=%s %s: вход %s / выход %s не найдена в trades",
				i, d.ExecutionID, d.Ticker,
				d.InDate.Format(time.RFC3339), d.OutDate.Format(time.RFC3339))
		} else {
			log.Printf("✅ Сделка %d %s: вход %s / выход %s совпала (trades[%d])",
				i, d.Ticker,
				d.InDate.Format(time.RFC3339), d.OutDate.Format(time.RFC3339), matched)
		}
	}
	return ok
}

// ============= Запись/чтение trades_test_1.txt =============

func writeTrades(path string, trades []Trade) error {
	var sb strings.Builder
	sb.WriteString("execID\tentry_order\tentry_date\tentry_side\texit_order\texit_date\texit_side\tsymbol\n")
	for _, t := range trades {
		fmt.Fprintf(&sb, "%d\t%s\t%s\t%d\t%s\t%s\t%s\n",
			t.N, t.EntryAt.Format(time.RFC3339), sideName(t.EntrySide),
			t.N+1, t.ExitAt.Format(time.RFC3339), sideName(t.ExitSide),
			t.Symbol,
		)
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
