package momentum

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	momentumapp "github.com/victor-diditskiy/finam-downloader/internal/momentum"
)

// Model модель экрана Momentum (реализует tea.Model)
type Model struct {
	Screen             common.Screen
	Command            common.Command
	MomentumCalculator momentumapp.MomentumCalculatorInterface
}

// Init инициализация (реализует tea.Model)
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update обновление (реализует tea.Model)
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View отображение (реализует tea.Model)
func (m *Model) View() string {
	return ""
}

// MomentumScreen экран для расчёта Momentum
type MomentumScreen struct {
	model         *Model
	selectedIdx   int
	buttons       []string
	isCalculating bool
	isCalculated  bool
	calcResult    *MomentumCalcResult
}

// MomentumCalcResult результат расчёта Momentum
type MomentumCalcResult struct {
	Success   bool
	Message   string
	Statistic momentumapp.MomentumStatistic
}

// NewMomentumScreen создаёт новый экран Momentum
func NewMomentumScreen(m interface {
	GetMomentumCalculator() momentumapp.MomentumCalculatorInterface
}) *MomentumScreen {
	return &MomentumScreen{
		model:       &Model{MomentumCalculator: m.GetMomentumCalculator()},
		selectedIdx: 0,
		buttons:     []string{"Рассчитать Momentum", "Назад"},
	}
}

// SetScreens устанавливает ссылки на экраны matador
func (s *MomentumScreen) SetScreens(screen common.Screen, cmd common.Command) {
	s.model.Screen = screen
	s.model.Command = cmd
}

// GetScreen возвращает текущий экран навигации
func (s *MomentumScreen) GetScreen() common.Screen {
	return s.model.Screen
}

// GetCommand возвращает текущую команду
func (s *MomentumScreen) GetCommand() common.Command {
	return s.model.Command
}

// Init инициализация
func (s *MomentumScreen) Init() tea.Cmd {
	return nil
}

// Update обновление экрана
func (s *MomentumScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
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
			s.isCalculated = false
			s.isCalculating = false
			s.model.Screen = common.ScreenMainMenu
			s.model.Command = common.CommandNone
			return s, nil
		}
	case MomentumCalcResult:
		s.isCalculating = false
		s.isCalculated = true
		s.calcResult = &msg
	}
	return s, nil
}

// handleEnter обработка Enter
func (s *MomentumScreen) handleEnter() (tea.Model, tea.Cmd) {
	if s.selectedIdx == 0 {
		s.isCalculating = true
		s.isCalculated = false
		return s, s.runCalculation()
	}
	s.isCalculated = false
	s.isCalculating = false
	s.model.Screen = common.ScreenMainMenu
	s.model.Command = common.CommandNone
	return s, nil
}

// View отображение экрана
func (s *MomentumScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Расчёт Momentum")

	if s.isCalculating && !s.isCalculated {
		processingStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
		return fmt.Sprintf("%s\n\n%s\n\n%s",
			header,
			processingStyle.Render("⟳ Расчёт Momentum в процессе..."),
			lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Подождите..."))
	}

	if s.isCalculated && s.calcResult != nil {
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
func (s *MomentumScreen) viewResult(_ string) string {
	result := s.calcResult

	var statusText string
	if result.Success {
		stat := result.Statistic
		statusText = fmt.Sprintf("✓ Расчёт Momentum завершён\n\n"+
			"Обработано тикеров: %d\n"+
			"Рассчитано Momentum: %d\n"+
			"Время выполнения: %s",
			stat.TickersCount, stat.MomentumCount, stat.Duration.Round(time.Second))
	} else {
		statusText = "✗ " + result.Message
	}

	if len(result.Statistic.Errors) > 0 {
		statusText += "\n\nОшибки:\n"
		for _, e := range result.Statistic.Errors {
			statusText += fmt.Sprintf("  • %s: %v\n", e.Ticker, e.Error)
		}
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("B/Q вернуться на главную")

	return fmt.Sprintf("%s\n\n%s\n\n%s", headerStyle.Render("Расчёт Momentum"), statusText, help)
}

// runCalculation запускает расчёт Momentum
func (s *MomentumScreen) runCalculation() tea.Cmd {
	return func() tea.Msg {
		if s.model.MomentumCalculator == nil {
			s.isCalculating = false
			s.isCalculated = true
			s.calcResult = &MomentumCalcResult{
				Success: false,
				Message: "MomentumCalculator не инициализирован",
			}
			return MomentumCalcResult{Success: false, Message: "MomentumCalculator не инициализирован"}
		}

		stat, err := s.model.MomentumCalculator.CalculateMomentum(context.Background())

		if err != nil {
			s.calcResult = &MomentumCalcResult{
				Success: false,
				Message: err.Error(),
			}
			return MomentumCalcResult{Success: false, Message: err.Error()}
		}

		s.calcResult = &MomentumCalcResult{
			Success:   true,
			Statistic: stat,
		}
		return MomentumCalcResult{Success: true, Statistic: stat}
	}
}

// joinLines объединяет строки
func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}