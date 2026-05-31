package matador

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

// ManualTickerScreen экран ручного выбора тикеров
type ManualTickerScreen struct {
	model     *Model
	tickers   []string      // Все тикеры
	selected  map[string]bool // Выбранные тикеры
	cursor    int           // Позиция курсора
	scroll    int           // Скролл
	height    int           // Высота видимой области
}

// NewManualTickerScreen создает экран ручного выбора тикеров
func NewManualTickerScreen(m *Model, tickers []string) *ManualTickerScreen {
	// Сортируем тикеры по алфавиту
	sorted := make([]string, len(tickers))
	copy(sorted, tickers)
	sort.Strings(sorted)

	return &ManualTickerScreen{
		model:    m,
		tickers:  sorted,
		selected: make(map[string]bool),
		cursor:   0,
		scroll:   0,
		height:   20, // По умолчанию
	}
}

// SetHeight устанавливает высоту видимой области
func (s *ManualTickerScreen) SetHeight(h int) {
	s.height = h
}

// Update обновление
func (s *ManualTickerScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Back):
		// Возврат на экран тикеров
		s.model.Screen = common.ScreenTickers
	case key.Matches(msg, common.Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Up):
		s.cursor = max(0, s.cursor-1)
		if s.cursor < s.scroll {
			s.scroll = s.cursor
		}
	case key.Matches(msg, common.Keys.Down):
		s.cursor = min(len(s.tickers)-1, s.cursor+1)
		if s.cursor >= s.scroll+s.height {
			s.scroll = s.cursor - s.height + 1
		}
	case key.Matches(msg, common.Keys.Toggle):
		// Переключение выбора
		if s.cursor < len(s.tickers) {
			ticker := s.tickers[s.cursor]
			s.selected[ticker] = !s.selected[ticker]
		}
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *ManualTickerScreen) handleEnter() (tea.Model, tea.Cmd) {
	// Собираем выбранные тикеры
	var selected []string
	for _, t := range s.tickers {
		if s.selected[t] {
			selected = append(selected, t)
		}
	}

	if len(selected) == 0 {
		// Нужно выбрать хотя бы один тикер
		return s.model, nil
	}

	// Сохраняем выбранные тикеры
	s.model.SelectedTickers = selected

	// Переход на экран дат
	s.model.Screen = common.ScreenDates
	return s.model, nil
}

// View отображение
func (s *ManualTickerScreen) View() string {
	// Ленивая загрузка тикеров при первом отображении
	if len(s.tickers) == 0 && s.model != nil {
		supertype := "Акции"
		if s.model.SelectedSecurityType == exporter.Futures {
			supertype = "Фьючерсы"
		}
		tickers, err := s.model.LoadAllTickers(supertype)
		if err != nil {
			return fmt.Sprintf("%s\n\n%s\n\n%s",
				lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тикеры"),
				lipgloss.NewStyle().Foreground(lipgloss.Color("red")).Render(fmt.Sprintf("Ошибка загрузки тикеров: %v", err)),
				lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("B/Q назад"))
		}
		if len(tickers) > 0 {
			sorted := make([]string, len(tickers))
			copy(sorted, tickers)
			sort.Strings(sorted)
			s.tickers = sorted
		}
	}

	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тикеры (пробел — выбор, Enter — подтвердить)")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, X/S — вкл/выкл, Enter — подтвердить, B/Q — назад")

	// Если тикеров нет
	if len(s.tickers) == 0 {
		return fmt.Sprintf("%s\n\n%s\n\n%s", header, lipgloss.NewStyle().Foreground(lipgloss.Color("red")).Render("Таблица тикеров пуста"), help)
	}

	// Вычисляем видимый диапазон
	start := s.scroll
	end := min(s.scroll+s.height, len(s.tickers))

	var lines []string
	for i := start; i < end; i++ {
		ticker := s.tickers[i]
		isSelected := s.selected[ticker]
		isCursor := i == s.cursor

		var line string
		if isSelected {
			line = common.SelectedStyle.Render(fmt.Sprintf("● %s", ticker))
		} else {
			line = common.InactiveStyle.Render(fmt.Sprintf("○ %s", ticker))
		}

		if isCursor {
			line = lipgloss.NewStyle().Background(lipgloss.Color("57")).Render(line)
		}

		lines = append(lines, line)
	}

	// Информация о выборе
	selectedCount := len(s.selected)
	var info string
	if selectedCount > 0 {
		info = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(fmt.Sprintf("Выбрано: %d", selectedCount))
	} else {
		info = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Выберите хотя бы один тикер")
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s", header, joinLines(lines), info, help)
}

// TickerCount возвращает количество тикеров
func (s *ManualTickerScreen) TickerCount() int {
	return len(s.tickers)
}

// SelectedCount возвращает количество выбранных тикеров
func (s *ManualTickerScreen) SelectedCount() int {
	return len(s.selected)
}