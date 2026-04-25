package priceloader

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Keys клавиши

var (
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	inactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// Keys клавиши
var Keys = struct {
	Enter     key.Binding
	Up        key.Binding
	Down      key.Binding
	Back      key.Binding
	Backspace key.Binding
	Toggle    key.Binding
}{
	Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "подтвердить")),
	Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "вверх")),
	Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "вниз")),
	Back:      key.NewBinding(key.WithKeys("b", "q"), key.WithHelp("b/q", "назад")),
	Backspace: key.NewBinding(key.WithKeys("backspace"), key.WithHelp("backspace", "удалить")),
	Toggle:    key.NewBinding(key.WithKeys("x", "s"), key.WithHelp("x/s", "выбор/снять")),
}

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
	case key.Matches(msg, Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, Keys.Down):
		s.selected = min(len(s.options)-1, s.selected+1)
	case key.Matches(msg, Keys.Back):
		// Выход из приложения
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *TickerScreen) handleEnter() (tea.Model, tea.Cmd) {
	switch s.selected {
	case 0: // Все тикеры - загружаем из SecuritiesStore
		tickers, err := s.model.loadAllTickers()
		if err != nil {
			s.model.Error = fmt.Sprintf("Не удалось загрузить тикеры из Securities: %v", err)
			s.model.Screen = ScreenResult
			return s.model, nil
		}
		if len(tickers) == 0 {
			s.model.Error = "Нет тикеров в Securities"
			s.model.Screen = ScreenResult
			return s.model, nil
		}
		s.model.SelectedTickers = tickers
		s.model.Screen = ScreenDates
	case 1: // Ручной выбор
		s.model.Screen = ScreenManualTickers
	case 2: // Торговые даты
		s.model.Screen = ScreenTradingDates
	}
	return s.model, nil
}

// View отображение
func (s *TickerScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тикеры")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q выход")

	var options []string
	for i, opt := range s.options {
		if i == s.selected {
			options = append(options, selectedStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			options = append(options, inactiveStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(options), help)
}