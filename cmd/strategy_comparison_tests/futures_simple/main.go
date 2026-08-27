package main

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/strategies/futures/universal_classic"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// execID — идентификатор прогона (executionID). Захардкожен: по нему достаются сделки из trades_test_1.txt.
const execID = "5e80f55e-a524-40a2-a7a8-40eea1f9df3e"

const tradesFile = "trades.txt"

// ============= Кастомный поставщик свечей =============

// candlesProvider реализует strategy.LatestCandlesProvider.
// ForLastDays отдаёт только первые longMA+1 склеенных свечей от начала периода
// (греющий горизонт), все последующие подаются в стратегию через OnBar.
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
	mu      sync.Mutex
	current time.Time
	records []orderRecord
	n       int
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

// takeRecords возвращает и очищает записанные заявки.
func (m *recordingOrderPlacer) takeRecords() []orderRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	recs := m.records
	m.records = nil
	return recs
}

// ============= Кастомный мок AssetService =============

// mockAssetService реализует finamclient.AssetService для тестового прогона.
// Не ходит в реальный gRPC-брокер: GetTime отдаёт фиксированное brokerTime
// (первая «живая» свеча), остальные методы не используются движком и возвращают nil.
type mockAssetService struct {
	brokerTime time.Time
}

func (m *mockAssetService) GetTime(_ context.Context) (time.Time, error) {
	return m.brokerTime, nil
}

func (m *mockAssetService) GetExchanges(_ context.Context) (*assets.ExchangesResponse, error) {
	return nil, nil
}

func (m *mockAssetService) GetAssets(_ context.Context) (*assets.AssetsResponse, error) {
	return nil, nil
}

func (m *mockAssetService) GetAsset(_ context.Context, _, _ string) (*assets.GetAssetResponse, error) {
	return nil, nil
}

func (m *mockAssetService) GetAssetParams(_ context.Context, _, _ string) (*assets.GetAssetParamsResponse, error) {
	return nil, nil
}

func (m *mockAssetService) GetSchedule(_ context.Context, _ string) (*assets.ScheduleResponse, error) {
	return nil, nil
}

// ============= Прогон на исторических данных =============

func runBacktest(ctx context.Context, glued []*store.PriceCandle, instrumentType string, config *trading_system.FuturesSimpleConfig, warmup int) []orderRecord {
	candles := &candlesProvider{glued: glued, warmup: warmup}
	placer := &recordingOrderPlacer{}

	s := universal_classic.NewFuturesUniversalClassic(placer, config)

	// brokerTime = первая «живая» свеча: движок пропускает свечи раньше brokerTime
	// как исторические, значит все подаваемые бары должны быть не раньше него.
	assetSvc := &mockAssetService{brokerTime: glued[warmup].Datetime}
	eng := engine.New(assetSvc, candles, s)

	runCtx, cancel := context.WithCancel(ctx)
	done := eng.Run(runCtx, glued[0].Ticker)

	// Подаём склеенные свечи (все, кроме греющего горизонта longMA+1) как «живые» бары.
	for _, candle := range glued[warmup:] {
		//candle.Datetime = candle.Datetime.Add(-time.Minute)
		placer.setNow(candle.Datetime)
		eng.SendPrice(runCtx, candle)
	}

	// Останавливаем Run. Since OnBar блокируется до приёма бара Run'ом, к этому моменту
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

	futuresSimpleTS := c.MustResolve("futuresSimpleTS").(*trading_system.FuturesSimpleTS)
	config := futuresSimpleTS.GetConfig().(*trading_system.FuturesSimpleConfig)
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

	records := runBacktest(ctx, glued, config.InstrumentType, config, 30)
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
