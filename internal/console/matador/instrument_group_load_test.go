package matador

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type groupProviderCall struct {
	ticker       string
	from, to     time.Time
	securityType exporter.SecurityType
}
type groupProviderFake struct{ calls chan groupProviderCall }

func (*groupProviderFake) Get1MPrices(context.Context, string, time.Time, time.Time, exporter.SecurityType) ([]*store.PriceCandle, error) {
	panic("unexpected non-stream provider")
}
func (p *groupProviderFake) Get1MPricesWithProgress(_ context.Context, ticker string, from, to time.Time, st exporter.SecurityType, _ map[string]bool) <-chan provider.ProviderUpdate {
	p.calls <- groupProviderCall{ticker, from, to, st}
	updates := make(chan provider.ProviderUpdate, 1)
	switch ticker {
	case "BAD":
		updates <- provider.ProviderUpdate{Error: errors.New("controlled provider failure")}
	case "GOOD":
		dt := from.Add(10 * time.Hour)
		updates <- provider.ProviderUpdate{Candles: []*store.PriceCandle{
			{Ticker: ticker, Datetime: dt, Date: dt.Format(time.DateOnly), Timeframe: store.Timeframe1m, Open: 10, High: 12, Low: 9, Close: 11, Vol: 2},
			{Ticker: ticker, Datetime: dt.Add(time.Minute), Date: dt.Format(time.DateOnly), Timeframe: store.Timeframe1m, Open: 11, High: 13, Low: 10, Close: 12, Vol: 3},
		}, Progress: &provider.ProviderProgress{CurrentDate: dt.Format(time.DateOnly), ProcessedDays: 1, TotalDays: 1, Progress: 100}}
	}
	close(updates)
	return updates
}

type groupPriceStoreFake struct {
	store.PriceCandleStoreInterface
	mu    sync.Mutex
	saved []store.PriceCandle
}

func (*groupPriceStoreFake) GetUniqueDatesFromPriceCandlesByTicker(context.Context, string, store.Timeframe) ([]time.Time, error) {
	return nil, nil
}
func (s *groupPriceStoreFake) AddBatchIgnoreDuplicates(_ context.Context, candles []store.PriceCandle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saved = append(s.saved, candles...)
	return nil
}

func TestGroupLoadExistingPipeline(t *testing.T) {
	for _, st := range []exporter.SecurityType{exporter.Shares, exporter.Futures, exporter.Index} {
		for _, manual := range []bool{false, true} {
			t.Run(groupTypeName(st)+map[bool]string{false: "/preset", true: "/manual"}[manual], func(t *testing.T) {
				m := groupModel()
				prices := &groupPriceStoreFake{}
				p := &groupProviderFake{calls: make(chan groupProviderCall, 3)}
				m.PriceProvider = p
				m.PriceCandleStore = prices
				m.InstrumentGroups.(*groupReaderFake).tickers = func(context.Context, string, string) ([]string, error) { return []string{"GOOD", "EMPTY", "BAD"}, nil }
				groupDeliver(t, m, groupOpen(t, m, st))
				groupDeliver(t, m, groupKey(m, tea.KeyEnter))
				if manual {
					for range 4 {
						groupKey(m, tea.KeyDown)
					}
					groupKey(m, tea.KeyEnter)
					for _, input := range []string{"2020-01-01", "2020-01-03"} {
						for _, r := range input {
							groupRune(m, r)
						}
						groupKey(m, tea.KeyEnter)
					}
					groupKey(m, tea.KeyEnter)
				} else {
					groupKey(m, tea.KeyDown)
					groupKey(m, tea.KeyEnter)
				}
				require.Equal(t, common.ScreenPriceLoadingConfirm, m.Screen)
				require.Empty(t, p.calls)
				require.Empty(t, prices.saved)
				from, to := *m.From, *m.To
				cmd := groupKey(m, tea.KeyEnter)
				require.Equal(t, common.ScreenProgress, m.Screen)
				// Ограниченное ожидание каждого сообщения; читаем до закрытия канала,
				// а не только StageDone: сохранение последних батчей завершается позднее.
				for cmd != nil {
					result := make(chan tea.Msg, 1)
					go func(c tea.Cmd) { result <- c() }(cmd)
					select {
					case msg := <-result:
						if msg == nil {
							cmd = nil
						} else {
							_, cmd = m.Update(msg)
						}
					case <-time.After(5 * time.Second):
						t.Fatal("loader did not complete")
					}
				}
				require.Len(t, p.calls, 3)
				seen := map[string]bool{}
				for range 3 {
					call := <-p.calls
					require.Equal(t, st, call.securityType)
					require.Equal(t, from, call.from)
					require.Equal(t, to, call.to)
					require.False(t, seen[call.ticker])
					seen[call.ticker] = true
				}
				require.Equal(t, common.ScreenResult, m.Screen)
				require.NotNil(t, m.ResultScreen)
				require.Equal(t, 2, m.ProgressScreen.CompletedCount())
				require.Equal(t, 1, m.ProgressScreen.ErrorCount())
				require.NoError(t, m.ProgressScreen.TickerStates()["EMPTY"].Error)
				require.ErrorContains(t, m.ProgressScreen.TickerStates()["BAD"].Error, "controlled provider failure")
				require.Equal(t, 2, m.Loader.LastCandles1mCount())
				require.Len(t, m.Loader.Errors(), 1)
				prices.mu.Lock()
				saved := append([]store.PriceCandle(nil), prices.saved...)
				prices.mu.Unlock()
				require.NotEmpty(t, saved)
				minuteCount, aggregateCount := 0, 0
				for _, c := range saved {
					require.Equal(t, "GOOD", c.Ticker)
					if c.Timeframe == store.Timeframe1m {
						minuteCount++
					} else {
						aggregateCount++
						require.GreaterOrEqual(t, c.CandleNum, int32(1))
					}
				}
				require.Equal(t, 2, minuteCount)
				require.Positive(t, aggregateCount)
			})
		}
	}
}
