package dividends

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/dividend/planner"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"gopkg.in/yaml.v3"
	"os"
)

// GoToMainMenuMsg сообщение для перехода на главный экран
type GoToMainMenuMsg struct{}

// Model модель экрана (реализует tea.Model)
type Model struct {
	Screen           common.Screen
	Command          common.Command
	DividendStore    store.DividendStore
	Securities       store.SecuritiesStoreInterface
	PriceCandleStore store.PriceCandleStoreInterface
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

// Screen экран загрузки дивидендов (реализует tea.Model)
type Screen struct {
	model        *Model
	selectedIdx  int
	buttons      []string
	isCalculated bool
	result       *Result
	isLoading    bool
}

// Result результат загрузки дивидендов
type Result struct {
	Success         bool
	Message         string
	DividendsLoaded int
	Error           error
}

// NewScreen создаёт новый экран дивидендов
func NewScreen(m *Model) *Screen {
	return &Screen{
		model:       m,
		selectedIdx: 0,
		buttons:     []string{"Загрузить дивиденды", "Назад"},
	}
}

// SetResult устанавливает результат загрузки
func (s *Screen) SetResult(result *Result) {
	s.isLoading = false
	s.isCalculated = true
	s.result = result
}

// Init инициализация экрана (реализует tea.Model)
func (s *Screen) Init() tea.Cmd {
	return nil
}

// Update обновление экрана
func (s *Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case Result:
		// Обработка результата загрузки
		s.isLoading = false
		s.isCalculated = true
		s.result = &msg
		return s, nil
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
			s.result = nil
			return s, func() tea.Msg { return GoToMainMenuMsg{} }
		}
	}
	return s, nil
}

// handleEnter обработка Enter
func (s *Screen) handleEnter() (tea.Model, tea.Cmd) {
	if s.selectedIdx == 0 && !s.isLoading {
		s.isLoading = true
		return s, s.runLoad()
	}
	if s.selectedIdx == 1 {
		s.isCalculated = false
		s.result = nil
		return s, func() tea.Msg { return GoToMainMenuMsg{} }
	}
	return s, nil
}

// View отображение экрана
func (s *Screen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Загрузка дивидендов")

	// Показываем индикатор загрузки
	if s.isLoading {
		loading := lipgloss.NewStyle().Foreground(lipgloss.Color("yellow")).Render("Загрузка...")
		return fmt.Sprintf("%s\n\n%s\n\n", header, loading)
	}

	// Если есть результат - показываем его
	if s.isCalculated && s.result != nil {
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

// viewResult отображение результата
func (s *Screen) viewResult(header string) string {
	result := s.result

	var statusText string
	if result.Success {
		statusText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("green")).
			Bold(true).
			Render(fmt.Sprintf("✓ Загружено %d дивидендов", result.DividendsLoaded))
	} else {
		statusText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("red")).
			Bold(true).
			Render("✗ " + result.Message)
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("B/Q вернуться на главную")

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, statusText, help)
}

// runLoad запускает загрузку дивидендов
func (s *Screen) runLoad() tea.Cmd {
	s.isLoading = true
	return func() tea.Msg {
		// Загружаем конфиг
		config, err := loadConfig()
		if err != nil {
			s.isLoading = false
			s.isCalculated = true
			s.result = &Result{
				Success:         false,
				Message:         fmt.Sprintf("Ошибка чтения конфига: %v", err),
				DividendsLoaded: 0,
				Error:           err,
			}
			return Result{Success: false, Message: fmt.Sprintf("Ошибка чтения конфига: %v", err)}
		}

		// Создаём загрузчик и парсер
		loader := planner.NewLoader(config)
		parser := planner.NewParser()

		// Создаём planner
		pln := planner.NewPlanner(loader, parser, s.model.DividendStore, s.model.Securities, s.model.PriceCandleStore)

		// Запускаем загрузку
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.TimeoutSeconds)*time.Second*3)
		defer cancel()

		count, err := pln.Run(ctx)
		s.isLoading = false
		s.isCalculated = true

		if err != nil {
			s.result = &Result{
				Success:         false,
				Message:         fmt.Sprintf("Ошибка загрузки: %v", err),
				DividendsLoaded: count,
				Error:           err,
			}
			return Result{Success: false, Message: fmt.Sprintf("Ошибка загрузки: %v", err), DividendsLoaded: count}
		}

		s.result = &Result{
			Success:         true,
			Message:         "Дивиденды загружены успешно",
			DividendsLoaded: count,
		}
		return Result{Success: true, Message: "Дивиденды загружены успешно", DividendsLoaded: count}
	}
}

// loadConfig загружает конфигурацию
func loadConfig() (*planner.Config, error) {
	data, err := os.ReadFile("config/dividends.yaml")
	if err != nil {
		return nil, fmt.Errorf("чтение файла: %w", err)
	}

	var config planner.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("парсинг YAML: %w", err)
	}

	// Значения по умолчанию
	if config.TimeoutSeconds == 0 {
		config.TimeoutSeconds = 10
	}
	if config.RetryCount == 0 {
		config.RetryCount = 3
	}

	return &config, nil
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
