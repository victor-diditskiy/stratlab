package matador

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

// SecurityTypeScreen — экран выбора типа инструмента.
type SecurityTypeScreen struct {
	model    *Model
	selected int
}

// NewSecurityTypeScreen создаёт экран с текущим типом инструмента.
func NewSecurityTypeScreen(m *Model) *SecurityTypeScreen {
	s := &SecurityTypeScreen{model: m}
	s.syncSelection()
	return s
}

func (s *SecurityTypeScreen) syncSelection() {
	s.selected = 0
	switch s.model.SelectedSecurityType {
	case exporter.Futures:
		s.selected = 1
	case exporter.Index:
		s.selected = 2
	}
}

// Update обрабатывает навигацию и подтверждение выбора.
func (s *SecurityTypeScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, common.Keys.Down):
		s.selected = min(2, s.selected+1)
	case key.Matches(msg, common.Keys.Enter):
		securityTypes := [...]exporter.SecurityType{exporter.Shares, exporter.Futures, exporter.Index}
		selected := securityTypes[s.selected]
		if selected != s.model.SelectedSecurityType {
			s.model.SelectedSecurityType = selected
			s.model.SelectedTickers = nil
			s.model.ManualTickerScreen = nil
		}
		s.model.Screen = common.ScreenTickers
		if selected == exporter.Futures {
			tickers, err := s.model.LoadAllTickers("Фьючерсы")
			if err != nil {
				s.model.Error = fmt.Sprintf("Не удалось загрузить фьючерсы из Securities: %v", err)
				s.model.Screen = common.ScreenResult
				return s.model, nil
			}
			s.model.SelectedTickers = tickers
			s.model.Error = ""
			s.model.Screen = common.ScreenDates
		}
	case key.Matches(msg, common.Keys.Back):
		s.syncSelection()
		s.model.Screen = common.ScreenTickers
	}
	return s.model, nil
}

// View отображает доступные типы инструментов.
func (s *SecurityTypeScreen) View() string {
	options := [...]string{"Акции", "Фьючерсы", "Индексы"}
	lines := make([]string, len(options))
	for i, option := range options {
		if i == s.selected {
			lines[i] = common.SelectedStyle.Render("▶ " + option)
		} else {
			lines[i] = common.InactiveStyle.Render("  " + option)
		}
	}
	return fmt.Sprintf("Выберите тип инструмента\n\n%s\n\n↑↓ выбор, Enter подтвердить, B/Q назад", joinLines(lines))
}
