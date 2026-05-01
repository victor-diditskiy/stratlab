package matador

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
)

// TradingDatesScreen экран для расчёта торговых дат
type TradingDatesScreen struct {
	model       *Model
	selectedIdx int
	buttons     []string
	isCalculated bool // флаг, что расчёт завершён
}

// NewTradingDatesScreen создаёт новый экран торговых дат
func NewTradingDatesScreen(m *Model) *TradingDatesScreen {
	return &TradingDatesScreen{
		model:       m,
		selectedIdx: 0,
		buttons:     []string{"Рассчитать торговые даты", "Назад"},
	}
}

// Update обновление экрана
func (s *TradingDatesScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Up):
		if s.selectedIdx > 0 {
			s.selectedIdx--
		}
	case key.Matches(msg, common.Keys.Down):
		if s.selectedIdx < len(s.buttons)-1 {
			s.selectedIdx++
		}
	case key.Matches(msg, common.Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Back):
		// Возврат в главное меню
		s.isCalculated = false
		s.model.Screen = common.ScreenMainMenu
		s.model.Command = common.CommandNone
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *TradingDatesScreen) handleEnter() (tea.Model, tea.Cmd) {
	if s.selectedIdx == 0 {
		// Запуск расчёта торговых дат
		return s.model, s.runCalculation()
	}
	// Возврат в главное меню
	s.isCalculated = false
	s.model.Screen = common.ScreenMainMenu
	s.model.Command = common.CommandNone
	return s.model, nil
}

// View отображение экрана
func (s *TradingDatesScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Торговые даты")

	// Если есть результат расчёта - показываем его
	if s.isCalculated && s.model.TDCalcResult != nil {
		return s.viewResult(header)
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	var options []string
	for i, opt := range s.buttons {
		if i == s.selectedIdx {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(options), help)
}

// viewResult отображение результата расчёта
func (s *TradingDatesScreen) viewResult(header string) string {
	result := s.model.TDCalcResult

	var statusText string
	if result.Success {
		statusText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("green")).
			Bold(true).
			Render("✓ " + result.Message)
	} else {
		statusText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("red")).
			Bold(true).
			Render("✗ " + result.Message)
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("B/Q вернуться на главную")

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, statusText, help)
}

// runCalculation запускает расчёт торговых дат
func (s *TradingDatesScreen) runCalculation() tea.Cmd {
	return func() tea.Msg {
		if s.model.TradingDateCalc == nil {
			s.isCalculated = true
			s.model.TDCalcResult = &TDCalcResult{
				Success: false,
				Message: "Calculator не инициализирован",
			}
			return TDCalcResult{Success: false, Message: "Calculator не инициализирован"}
		}

		err := s.model.TradingDateCalc.Calculate(context.Background())
		s.isCalculated = true

		if err != nil {
			s.model.TDCalcResult = &TDCalcResult{
				Success: false,
				Message: fmt.Sprintf("Ошибка расчёта: %v", err),
			}
			return TDCalcResult{Success: false, Message: fmt.Sprintf("Ошибка расчёта: %v", err)}
		}

		s.model.TDCalcResult = &TDCalcResult{
			Success: true,
			Message: "Расчёт торговых дат завершён успешно",
		}
		return TDCalcResult{Success: true, Message: "Расчёт торговых дат завершён успешно"}
	}
}