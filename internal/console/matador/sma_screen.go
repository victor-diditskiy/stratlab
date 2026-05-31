package matador

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/sma"
)

// SMAScreen экран для расчёта SMA
type SMAScreen struct {
	model         *Model
	selectedIdx   int
	buttons       []string
	isCalculating bool // расчёт в процессе
	isCalculated  bool // расчёт завершён
	calcResult    *SMACalcResult
}

// SMACalcResult результат расчёта SMA
type SMACalcResult struct {
	Success    bool
	Message    string
	Statistic  sma.Statistic
}

// NewSMAScreen создаёт новый экран SMA
func NewSMAScreen(m *Model) *SMAScreen {
	return &SMAScreen{
		model:       m,
		selectedIdx: 0,
		buttons:     []string{"Рассчитать SMA", "Назад"},
	}
}

// Init инициализация (реализует tea.Model)
func (s *SMAScreen) Init() tea.Cmd {
	return nil
}

// Update обновление экрана (реализует tea.Model)
func (s *SMAScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	case SMACalcResult:
		s.isCalculating = false
		s.isCalculated = true
		s.calcResult = &msg
	}
	return s, nil
}

// handleEnter обработка Enter
func (s *SMAScreen) handleEnter() (tea.Model, tea.Cmd) {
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
func (s *SMAScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Расчёт SMA")

	// Показываем сообщение "в процессе"
	if s.isCalculating && !s.isCalculated {
		processingStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
		return fmt.Sprintf("%s\n\n%s\n\n%s",
			header,
			processingStyle.Render("⟳ Расчёт SMA в процессе..."),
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
func (s *SMAScreen) viewResult(_ string) string {
	result := s.calcResult

	var statusText string
	if result.Success {
		stat := result.Statistic
		statusText = fmt.Sprintf("✓ Расчёт SMA завершён\n\n"+
			"Обработано тикеров: %d\n"+
			"Рассчитано SMA: %d\n"+
			"Время выполнения: %s",
			stat.TickersCount, stat.SMACount, stat.Duration.Round(time.Second))
	} else {
		statusText = "✗ " + result.Message
	}

	// Добавляем ошибки если есть
	if len(result.Statistic.Errors) > 0 {
		statusText += "\n\nОшибки:\n"
		for _, e := range result.Statistic.Errors {
			statusText += fmt.Sprintf("  • %s: %v\n", e.Ticker, e.Error)
		}
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("B/Q вернуться на главную")

	return fmt.Sprintf("%s\n\n%s\n\n%s", headerStyle.Render("Расчёт SMA"), statusText, help)
}

// runCalculation запускает расчёт SMA
func (s *SMAScreen) runCalculation() tea.Cmd {
	return func() tea.Msg {
		if s.model.SMACalculator == nil {
			s.isCalculating = false
			s.isCalculated = true
			s.calcResult = &SMACalcResult{
				Success: false,
				Message: "SMACalculator не инициализирован",
			}
			return SMACalcResult{Success: false, Message: "SMACalculator не инициализирован"}
		}

		// Получаем тикеры
		supertype := "Акции"
		if s.model.SelectedSecurityType == exporter.Futures {
			supertype = "Фьючерсы"
		}
		tickers, err := s.model.LoadAllTickers(supertype)
		if err != nil {
			s.isCalculating = false
			s.isCalculated = true
			s.calcResult = &SMACalcResult{
				Success: false,
				Message: fmt.Sprintf("Ошибка получения тикеров: %v", err),
			}
			return SMACalcResult{Success: false, Message: fmt.Sprintf("Ошибка получения тикеров: %v", err)}
		}

		// Запускаем расчёт
		stat, err := s.model.SMACalculator.Calculate(context.Background(), tickers, []string{"1d"}, sma.DefaultPeriods)
		s.isCalculating = false
		s.isCalculated = true

		if err != nil {
			s.calcResult = &SMACalcResult{
				Success: false,
				Message: fmt.Sprintf("Ошибка расчёта: %v", err),
				Statistic: stat,
			}
			return SMACalcResult{Success: false, Message: fmt.Sprintf("Ошибка расчёта: %v", err), Statistic: stat}
		}

		s.calcResult = &SMACalcResult{
			Success:   true,
			Message:   "Расчёт SMA завершён",
			Statistic: stat,
		}

		// Логирование ошибок в файл если есть
		if len(stat.Errors) > 0 {
			s.saveErrorsToLog(stat.Errors)
		}

		return SMACalcResult{Success: true, Message: "Расчёт SMA завершён", Statistic: stat}
	}
}

// saveErrorsToLog сохраняет ошибки в лог-файл
func (s *SMAScreen) saveErrorsToLog(errors []sma.TickerError) {
	// Создаём директорию logs/sma
	logDir := "logs/sma"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("Ошибка создания директории логов: %v", err)
		return
	}

	// Создаём файл с timestamp
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	logFile := filepath.Join(logDir, fmt.Sprintf("%s.log", timestamp))

	file, err := os.Create(logFile)
	if err != nil {
		log.Printf("Ошибка создания файла логов: %v", err)
		return
	}
	defer file.Close()

	// Записываем ошибки
	for _, e := range errors {
		fmt.Fprintf(file, "%s: %v\n", e.Ticker, e.Error)
	}

	log.Printf("Ошибки сохранены в файл: %s", logFile)
}