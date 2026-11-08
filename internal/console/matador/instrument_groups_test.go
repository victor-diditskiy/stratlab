package matador

import (
	"context"
	"errors"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type groupReaderFake struct {
	types   func(context.Context, string) ([]string, error)
	tickers func(context.Context, string, string) ([]string, error)
}

func (r *groupReaderFake) InstrumentTypes(ctx context.Context, supertype string) ([]string, error) {
	return r.types(ctx, supertype)
}
func (r *groupReaderFake) InstrumentTickers(ctx context.Context, supertype, group string) ([]string, error) {
	return r.tickers(ctx, supertype, group)
}

type groupSecuritiesFake struct{ store.SecuritiesStoreInterface }

func (groupSecuritiesFake) GetSecurities(_ context.Context, supertype string) ([]*store.Security, error) {
	return []*store.Security{{TradeCode: supertype + "-old"}}, nil
}

func groupModel() *Model {
	securities := groupSecuritiesFake{}
	m := NewModel(loader.NewLoader(securities, nil, nil, exporter.Shares), nil, securities, nil, nil, nil, nil, nil, nil)
	m.InstrumentGroups = &groupReaderFake{
		types: func(context.Context, string) ([]string, error) { return []string{"Z", "A", "A", "", " \t"}, nil },
		tickers: func(context.Context, string, string) ([]string, error) {
			return []string{"BBB", "AAA", "AAA", " "}, nil
		},
	}
	return m
}
func groupKey(m *Model, k tea.KeyType) tea.Cmd { _, cmd := m.Update(tea.KeyMsg{Type: k}); return cmd }
func groupRune(m *Model, r rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	return cmd
}
func groupDeliver(t *testing.T, m *Model, cmd tea.Cmd) {
	t.Helper()
	require.NotNil(t, cmd)
	m.Update(cmd())
}
func groupOpen(t *testing.T, m *Model, securityType exporter.SecurityType) tea.Cmd {
	t.Helper()
	groupKey(m, tea.KeyEnter) // Меню → загрузка цен.
	require.Equal(t, common.CommandPriceLoad, m.Command)
	groupKey(m, tea.KeyEnter) // Выбор supertype.
	for i := exporter.Shares; i < securityType; i++ {
		groupKey(m, tea.KeyDown)
	}
	groupKey(m, tea.KeyEnter)
	if securityType == exporter.Futures {
		require.Equal(t, common.ScreenDates, m.Screen)
		groupRune(m, 'b') // Старый прямой переход и старый возврат.
	}
	require.Equal(t, common.ScreenTickers, m.Screen)
	for range 4 {
		groupKey(m, tea.KeyDown)
	}
	require.Contains(t, m.View(), "Загрузить по instrument_type")
	return groupKey(m, tea.KeyEnter)
}

func TestInstrumentGroupSelection(t *testing.T) {
	for _, st := range []exporter.SecurityType{exporter.Shares, exporter.Futures, exporter.Index} {
		t.Run(groupTypeName(st), func(t *testing.T) {
			m := groupModel()
			reader := m.InstrumentGroups.(*groupReaderFake)
			reader.types = func(ctx context.Context, s string) ([]string, error) {
				require.Equal(t, groupTypeName(st), s)
				deadline, ok := ctx.Deadline()
				require.True(t, ok)
				require.LessOrEqual(t, time.Until(deadline), 5*time.Second)
				return []string{"Z", "A", "A", "", "\t"}, nil
			}
			reader.tickers = func(_ context.Context, s, g string) ([]string, error) {
				require.Equal(t, groupTypeName(st), s)
				require.Equal(t, "A", g)
				return []string{"BBB", "AAA", "AAA", " "}, nil
			}
			cmd := groupOpen(t, m, st)
			require.Contains(t, m.View(), "Чтение справочника")
			require.Nil(t, groupKey(m, tea.KeyEnter))
			groupDeliver(t, m, cmd)
			require.Equal(t, []string{"A", "Z"}, m.instrumentGroups.groups)
			require.Contains(t, m.View(), groupTypeName(st))
			groupDeliver(t, m, groupKey(m, tea.KeyEnter))
			require.Equal(t, []string{"AAA", "BBB"}, m.SelectedTickers)
			require.Equal(t, common.ScreenDates, m.Screen)
			groupKey(m, tea.KeyDown) // Текущий год.
			groupKey(m, tea.KeyEnter)
			require.Equal(t, common.ScreenPriceLoadingConfirm, m.Screen)
			view := m.View()
			for _, part := range []string{"instrument_type: A", groupTypeName(st), "2 тикеров", m.From.Format("2006-01-02"), m.To.Format("2006-01-02")} {
				require.Contains(t, view, part)
			}
			require.Nil(t, m.ProgressScreen) // До согласия loader не запущен.
		})
	}
}
func groupTypeName(st exporter.SecurityType) string {
	return map[exporter.SecurityType]string{exporter.Shares: "Акции", exporter.Futures: "Фьючерсы", exporter.Index: "Индексы"}[st]
}

func TestInstrumentGroupNavigationAndReset(t *testing.T) {
	m := groupModel()
	groupDeliver(t, m, groupOpen(t, m, exporter.Shares))
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	m.SelectedTickers = []string{"OLD"}
	m.From = &old
	m.To = &old
	m.LastLoadDate = &old
	m.Error = "OLD"
	m.Result = &LoadResult{}
	m.Progress["OLD"] = TickerProgress{}
	m.ManualDatesScreen.input = "OLD"
	groupKey(m, tea.KeyDown) // Z
	groupDeliver(t, m, groupKey(m, tea.KeyEnter))
	require.Nil(t, m.From)
	require.Nil(t, m.To)
	require.Nil(t, m.LastLoadDate)
	require.Empty(t, m.Error)
	require.Empty(t, m.Progress)
	require.Nil(t, m.Result)
	require.Empty(t, m.ManualDatesScreen.input)
	groupRune(m, 'b')
	require.Equal(t, common.ScreenInstrumentGroups, m.Screen)
	require.Equal(t, 1, m.instrumentGroups.cursor)
	require.Empty(t, m.SelectedTickers)
	require.Empty(t, m.SelectedInstrumentType)
	groupDeliver(t, m, groupKey(m, tea.KeyEnter))
	for range 4 {
		groupKey(m, tea.KeyDown)
	}
	groupKey(m, tea.KeyEnter)
	require.Equal(t, common.ScreenManualDates, m.Screen)
	groupRune(m, 'q')
	require.Equal(t, common.ScreenDates, m.Screen)
	groupRune(m, 'q')
	require.Equal(t, common.ScreenInstrumentGroups, m.Screen)
	groupRune(m, 'q')
	require.Equal(t, common.ScreenTickers, m.Screen)
	require.Nil(t, m.instrumentGroups)
	// Старый ручной и массовый способы по-прежнему достижимы.
	m.TickerScreen.selected = 2
	groupKey(m, tea.KeyEnter)
	require.Equal(t, common.ScreenManualTickers, m.Screen)
	groupKey(m, tea.KeyEscape)
	require.Equal(t, common.ScreenMainMenu, m.Screen)
	groupKey(m, tea.KeyEnter)
	m.TickerScreen.selected = 1
	groupKey(m, tea.KeyEnter)
	require.Equal(t, []string{"Акции-old"}, m.SelectedTickers)
	require.Equal(t, common.ScreenDates, m.Screen)
	groupRune(m, 'b')
	require.Equal(t, common.ScreenTickers, m.Screen)
	m.TickerScreen.selected = 0
	groupKey(m, tea.KeyEnter)
	groupKey(m, tea.KeyDown)
	groupKey(m, tea.KeyEnter)
	require.Equal(t, exporter.Futures, m.SelectedSecurityType)
	require.Equal(t, []string{"Фьючерсы-old"}, m.SelectedTickers)
}

func TestInstrumentGroupErrorsAndRetry(t *testing.T) {
	for _, stage := range []string{"groups", "tickers"} {
		for _, failure := range []string{"empty", "error", "timeout", "missing"} {
			t.Run(stage+"/"+failure, func(t *testing.T) {
				m := groupModel()
				reader := m.InstrumentGroups.(*groupReaderFake)
				cmd := groupOpen(t, m, exporter.Shares)
				if stage == "tickers" {
					groupDeliver(t, m, cmd)
				}
				fail := func() ([]string, error) {
					switch failure {
					case "empty":
						return nil, nil
					case "timeout":
						return nil, context.DeadlineExceeded
					default:
						return nil, errors.New("read failed")
					}
				}
				if stage == "groups" {
					reader.types = func(context.Context, string) ([]string, error) { return fail() }
				} else {
					reader.tickers = func(context.Context, string, string) ([]string, error) { return fail() }
					cmd = groupKey(m, tea.KeyEnter)
				}
				// Зависимость захватывается на старте запроса, новый вход проверяет её отсутствие.
				if failure == "missing" {
					groupKey(m, tea.KeyEscape)
					m.InstrumentGroups = nil
					cmd = groupOpen(t, m, exporter.Shares)
				}
				groupDeliver(t, m, cmd)
				require.Equal(t, common.ScreenInstrumentGroups, m.Screen)
				require.NotEmpty(t, m.instrumentGroups.err)
				require.Empty(t, m.SelectedTickers)
				require.Nil(t, m.ProgressScreen)
				m.InstrumentGroups = &groupReaderFake{types: func(context.Context, string) ([]string, error) { return []string{"A"}, nil }, tickers: func(context.Context, string, string) ([]string, error) { return []string{"NEW"}, nil }}
				groupDeliver(t, m, groupKey(m, tea.KeyEnter))
				if m.Screen == common.ScreenInstrumentGroups {
					groupDeliver(t, m, groupKey(m, tea.KeyEnter))
				}
				require.Equal(t, []string{"NEW"}, m.SelectedTickers)
				require.Empty(t, m.instrumentGroups.err)
			})
		}
	}
}

func TestInstrumentGroupStaleResponses(t *testing.T) {
	for _, tickers := range []bool{false, true} {
		for _, oldError := range []bool{false, true} {
			t.Run(map[bool]string{false: "groups", true: "tickers"}[tickers]+map[bool]string{false: "/success", true: "/error"}[oldError], func(t *testing.T) {
				m := groupModel()
				cmd := groupOpen(t, m, exporter.Shares)
				if tickers {
					groupDeliver(t, m, cmd)
				}
				entered, release := make(chan struct{}), make(chan struct{})
				var oldCtx context.Context
				read := func(ctx context.Context) ([]string, error) {
					oldCtx = ctx
					close(entered)
					<-release
					if oldError {
						return nil, errors.New("late")
					}
					return []string{"OLD"}, nil
				}
				r := m.InstrumentGroups.(*groupReaderFake)
				if tickers {
					r.tickers = func(ctx context.Context, _, _ string) ([]string, error) { return read(ctx) }
					cmd = groupKey(m, tea.KeyEnter)
				} else {
					r.types = func(ctx context.Context, _ string) ([]string, error) { return read(ctx) }
				}
				done := make(chan tea.Msg, 1)
				go func() { done <- cmd() }()
				<-entered
				require.Contains(t, m.View(), "Чтение справочника")
				require.Nil(t, groupKey(m, tea.KeyEnter))
				groupKey(m, tea.KeyEscape)
				require.ErrorIs(t, oldCtx.Err(), context.Canceled)
				m.InstrumentGroups = &groupReaderFake{types: func(context.Context, string) ([]string, error) { return []string{"NEW"}, nil }, tickers: func(context.Context, string, string) ([]string, error) { return []string{"NEW"}, nil }}
				// Повторный вход с тем же supertype/группой — другое поколение.
				m.TickerScreen.selected = 0
				groupDeliver(t, m, groupOpen(t, m, exporter.Shares))
				groupDeliver(t, m, groupKey(m, tea.KeyEnter))
				require.Equal(t, common.ScreenDates, m.Screen)
				close(release)
				m.Update(<-done)
				require.Equal(t, common.ScreenDates, m.Screen)
				require.Equal(t, []string{"NEW"}, m.SelectedTickers)
				require.Empty(t, m.instrumentGroups.err)
			})
		}
	}
}

func TestInstrumentGroupEscapeAndDecline(t *testing.T) {
	for _, screen := range []common.Screen{common.ScreenInstrumentGroups, common.ScreenDates, common.ScreenManualDates, common.ScreenPriceLoadingConfirm} {
		t.Run(string(rune('A'+screen)), func(t *testing.T) {
			m := groupModel()
			groupDeliver(t, m, groupOpen(t, m, exporter.Shares))
			if screen != common.ScreenInstrumentGroups {
				groupDeliver(t, m, groupKey(m, tea.KeyEnter))
			}
			if screen == common.ScreenManualDates {
				m.DatesScreen.selected = 4
				groupKey(m, tea.KeyEnter)
			}
			if screen == common.ScreenPriceLoadingConfirm {
				groupKey(m, tea.KeyEnter)
				groupKey(m, tea.KeyDown)
				groupKey(m, tea.KeyEnter)
			} else {
				groupKey(m, tea.KeyEscape)
			}
			require.Equal(t, common.ScreenMainMenu, m.Screen)
			require.Nil(t, m.instrumentGroups)
			require.Empty(t, m.SelectedTickers)
			require.Nil(t, m.ProgressScreen)
		})
	}
	m := groupModel()
	m.Command = common.CommandTradingSystems
	m.Screen = common.ScreenTickers
	require.NotContains(t, m.View(), "Загрузить по instrument_type")
	for range 10 {
		groupKey(m, tea.KeyDown)
	}
	require.Equal(t, 3, m.TickerScreen.selected)
}

func TestInstrumentGroupStaleWhileCurrentPending(t *testing.T) {
	for _, nextType := range []exporter.SecurityType{exporter.Shares, exporter.Index} {
		m := groupModel()
		old := groupOpen(t, m, exporter.Shares)
		groupKey(m, tea.KeyEscape)
		current := groupOpen(t, m, nextType)
		m.Update(old())
		require.True(t, m.instrumentGroups.pending)
		require.Empty(t, m.instrumentGroups.groups)
		groupDeliver(t, m, current)
		old = groupKey(m, tea.KeyEnter)
		// Возврат прерывает чтение; повторное подтверждение той же группы имеет новый id.
		groupRune(m, 'b')
		m.TickerScreen.selected = 4
		groupDeliver(t, m, groupKey(m, tea.KeyEnter))
		current = groupKey(m, tea.KeyEnter)
		m.Update(old())
		require.True(t, m.instrumentGroups.pending)
		require.Empty(t, m.SelectedTickers)
		groupDeliver(t, m, current)
		require.Equal(t, common.ScreenDates, m.Screen)
	}
}
