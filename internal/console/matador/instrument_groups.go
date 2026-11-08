package matador

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

// InstrumentGroupReader задаётся потребителем; общий securities-интерфейс не расширяется.
type InstrumentGroupReader interface {
	InstrumentTypes(context.Context, string) ([]string, error)
	InstrumentTickers(context.Context, string, string) ([]string, error)
}

type instrumentGroupScreen struct {
	groups  []string
	cursor  int
	pending bool
	err     string
	cancel  context.CancelFunc
}

type instrumentGroupResult struct {
	request      uint64
	securityType exporter.SecurityType
	tickers      bool
	values       []string
	err          error
}

func (m *Model) supertype() string {
	switch m.SelectedSecurityType {
	case exporter.Futures:
		return "Фьючерсы"
	case exporter.Index:
		return "Индексы"
	default:
		return "Акции"
	}
}

func (m *Model) openInstrumentGroups() tea.Cmd {
	m.resetForNewLoad()
	m.instrumentGroups = &instrumentGroupScreen{}
	m.Screen = common.ScreenInstrumentGroups
	return m.readInstrumentGroups(false)
}

func (m *Model) leaveInstrumentGroups() {
	m.groupRequestID++
	if m.instrumentGroups != nil && m.instrumentGroups.cancel != nil {
		m.instrumentGroups.cancel()
	}
	m.instrumentGroups = nil
	m.SelectedInstrumentType = ""
}

func (m *Model) readInstrumentGroups(tickers bool) tea.Cmd {
	s := m.instrumentGroups
	if s == nil || s.pending {
		return nil
	}
	m.clearLoadSelection()
	s.pending, s.err = true, ""
	m.groupRequestID++
	request, securityType := m.groupRequestID, m.SelectedSecurityType
	supertype, group, reader := m.supertype(), m.SelectedInstrumentType, m.InstrumentGroups
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	s.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		result := instrumentGroupResult{request: request, securityType: securityType, tickers: tickers}
		if reader == nil {
			result.err = fmt.Errorf("источник групп инструментов недоступен")
		} else if tickers {
			result.values, result.err = reader.InstrumentTickers(ctx, supertype, group)
		} else {
			result.values, result.err = reader.InstrumentTypes(ctx, supertype)
		}
		return result
	}
}

func (m *Model) acceptInstrumentGroups(msg instrumentGroupResult) (tea.Model, tea.Cmd) {
	s := m.instrumentGroups
	if s == nil || m.Screen != common.ScreenInstrumentGroups || msg.request != m.groupRequestID || msg.securityType != m.SelectedSecurityType {
		return m, nil
	}
	s.pending = false
	if msg.err != nil {
		s.err = fmt.Sprintf("Не удалось прочитать справочник: %v", msg.err)
		return m, nil
	}
	values := groupValues(msg.values)
	if msg.tickers {
		if len(values) == 0 {
			s.err = "В выбранной группе нет пригодных тикеров"
			return m, nil
		}
		m.SelectedTickers = values
		m.Screen = common.ScreenDates
	} else {
		s.groups, s.cursor = values, 0
		if len(values) == 0 {
			s.err = "Нет доступных instrument_type"
		}
	}
	return m, nil
}

func groupValues(values []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, value := range values {
		if strings.TrimSpace(value) != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}

func (m *Model) updateInstrumentGroups(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := m.instrumentGroups
	if s == nil {
		return m, nil
	}
	switch {
	case key.Matches(msg, common.Keys.Back):
		m.resetForNewLoad()
		m.Screen = common.ScreenTickers
	case s.pending:
		return m, nil
	case key.Matches(msg, common.Keys.Up):
		s.cursor = max(0, s.cursor-1)
		s.err = ""
	case key.Matches(msg, common.Keys.Down):
		s.cursor = max(0, min(len(s.groups)-1, s.cursor+1))
		s.err = ""
	case key.Matches(msg, common.Keys.Enter):
		if len(s.groups) == 0 {
			return m, m.readInstrumentGroups(false)
		}
		m.SelectedInstrumentType = s.groups[s.cursor]
		return m, m.readInstrumentGroups(true)
	}
	return m, nil
}

func (m *Model) instrumentGroupsView() string {
	lines := []string{"Выберите instrument_type", "Тип ЦБ: " + m.supertype(), ""}
	if s := m.instrumentGroups; s != nil {
		start := max(0, s.cursor-7)
		for i := start; i < min(len(s.groups), start+15); i++ {
			prefix := "  "
			if i == s.cursor {
				prefix = "▶ "
			}
			lines = append(lines, prefix+s.groups[i])
		}
		if s.pending {
			lines = append(lines, "Чтение справочника…")
		}
		if s.err != "" {
			lines = append(lines, s.err, "Enter — повторить чтение")
		}
	}
	return strings.Join(append(lines, "", "↑↓ выбор, Enter подтвердить, B/Q назад, Esc меню"), "\n")
}

func (m *Model) returnToInstrumentGroups() {
	m.clearLoadSelection()
	m.SelectedInstrumentType = ""
	m.Screen = common.ScreenInstrumentGroups
}
