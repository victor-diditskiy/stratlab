package matador

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
)

// TickerScreen экран выбора тикеров
type TickerScreen struct {
	model    *Model
	selected int
	options  []string
}

// NewTickerScreen создает экран выбора тикеров
func NewTickerScreen(m *Model) *TickerScreen {
	return &TickerScreen{
		model:    m,
		selected: 0,
		options: []string{
			"Загрузить по всем тикерам из Securities",
			"Выбрать тикеры вручную",
			"Рассчитать торговые даты",
		},
	}
}

// Update обновление
func (s *TickerScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, common.Keys.Down):
		s.selected = min(len(s.options)-1, s.selected+1)
	case key.Matches(msg, common.Keys.Back):
		// Возврат в главное меню
		s.model.Screen = common.ScreenMainMenu
		s.model.Command = common.CommandNone
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *TickerScreen) handleEnter() (tea.Model, tea.Cmd) {
	switch s.selected {
	case 0: // Все тикеры - загружаем из SecuritiesStore
		tickers, err := s.model.LoadAllTickers()
		if err != nil {
			s.model.Error = fmt.Sprintf("Не удалось загрузить тикеры из Securities: %v", err)
			s.model.Screen = common.ScreenResult
			return s.model, nil
		}
		if len(tickers) == 0 {
			s.model.Error = "Нет тикеров в Securities"
			s.model.Screen = common.ScreenResult
			return s.model, nil
		}
		s.model.SelectedTickers = tickers
		s.model.Screen = common.ScreenDates
	case 1: // Ручной выбор
		s.model.Screen = common.ScreenManualTickers
	case 2: // Торговые даты
		s.model.Screen = common.ScreenTradingDates
	}
	return s.model, nil
}

// View отображение
func (s *TickerScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тикеры")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	var options []string
	for i, opt := range s.options {
		if i == s.selected {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(options), help)
}