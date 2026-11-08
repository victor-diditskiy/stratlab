package matador

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

var (
	selectedDateStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	inactiveDateStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// DatesScreen экран выбора диапазона дат
type DatesScreen struct {
	model    *Model
	selected int
	options  []string
}

// NewDatesScreen создает экран выбора дат
func NewDatesScreen(m *Model) *DatesScreen {
	options := []string{
		"С последней загрузки",
		"За текущий год",
		"За 2 года",
		"За 5 лет",
		"Ручной диапазон",
	}
	return &DatesScreen{
		model:    m,
		selected: 0,
		options:  options,
	}
}

// Update обновление
func (s *DatesScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, common.Keys.Down):
		s.selected = min(len(s.options)-1, s.selected+1)
	case key.Matches(msg, common.Keys.Back):
		if s.model.instrumentGroups != nil {
			s.model.returnToInstrumentGroups()
		} else {
			s.model.SetScreen(common.ScreenTickers)
		}
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *DatesScreen) handleEnter() (tea.Model, tea.Cmd) {
	switch s.selected {
	case 0, 1, 2, 3: // Все кроме "Ручной диапазон"
		return s.proceedToConfirmation()
	case 4: // Ручной диапазон
		s.model.SetScreen(common.ScreenManualDates)
	}
	return s.model, nil
}

// proceedToConfirmation переходит к экрану подтверждения
func (s *DatesScreen) proceedToConfirmation() (tea.Model, tea.Cmd) {
	// Определяем диапазон дат и сохраняем в модель
	from, to := s.getDateRange()
	s.model.From = &from
	s.model.To = &to

	// Если выбрана команда ТС - переходим на экран подтверждения ТС
	if s.model.Command == common.CommandTradingSystems {
		s.model.SetScreen(common.ScreenTradingSystemsConfirm)
		return s.model, nil
	}

	// Проверяем наличие loader
	if s.model.Loader == nil || len(s.model.SelectedTickers) == 0 {
		s.model.SetScreen(common.ScreenResult)
		return s.model, nil
	}

	// Debug: логирование начала загрузки
	if debug.IsEnabled() {
		supertype := "Акции"
		if s.model.SelectedSecurityType == exporter.Futures {
			supertype = "Фьючерсы"
		}
		allTickers, _ := s.model.LoadAllTickers(supertype)
		if len(s.model.SelectedTickers) == len(allTickers) {
			debug.Log("ALL TICKERS SELECTED")
		} else {
			debug.Log("Selected tickers: %v", s.model.SelectedTickers)
		}
		debug.Log("FROM:%s TO:%s", from.Format("2006-01-02"), to.Format("2006-01-02"))
	}

	// Переходим на экран подтверждения
	s.model.SetScreen(common.ScreenPriceLoadingConfirm)
	s.model.ConfirmScreen = NewConfirmScreen(s.model)
	return s.model, nil
}

// getDateRange возвращает диапазон дат на основе выбранной опции
func (s *DatesScreen) getDateRange() (time.Time, time.Time) {
	today := time.Date(now().Year(), now().Month(), now().Day(), 0, 0, 0, 0, time.UTC)

	switch s.selected {
	case 0: // С последней загрузки
		to := today.Add(-time.Minute)

		if s.model.LastLoadDate != nil {
			from := s.model.LastLoadDate.AddDate(0, 0, 1) // день после последней загрузки
			return from, to
		}
		// Если нет данных о последней загрузке - 30 дней
		return today.AddDate(0, 0, -30), to

	case 1: // За текущий год
		from := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		return from, today

	case 2: // За 2 года
		// Прошлый год: весь год, Текущий год: до вчера
		from := time.Date(today.Year()-1, 1, 1, 0, 0, 0, 0, time.UTC)
		to := today.AddDate(0, 0, -1)
		return from, to

	case 3: // За 5 лет
		// 4 года назад: с 1 января по 31 декабря, Текущий год: до вчера
		from := time.Date(today.Year()-4, 1, 1, 0, 0, 0, 0, time.UTC)
		to := today.AddDate(0, 0, -1)
		return from, to

	case 4: // Ручной диапазон
		to := today
		if s.model.To != nil {
			to = *s.model.To
		}
		from := to.AddDate(0, 0, -30)
		if s.model.From != nil {
			from = *s.model.From
		}
		return from, to
	}

	// По умолчанию 30 дней
	return today.AddDate(0, 0, -30), today
}

// now возвращает текущее время (можно замокать в тестах)
var now = time.Now

// View отображение
func (s *DatesScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите диапазон дат")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	var options []string
	for i, opt := range s.options {
		if i == s.selected {
			options = append(options, selectedDateStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			options = append(options, inactiveDateStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	// Показать диапазон по умолчанию, если есть LastLoadDate
	var info string
	if s.model.LastLoadDate != nil {
		info = fmt.Sprintf("\nПоследняя загрузка: %s", s.model.LastLoadDate.Format("2006-01-02"))
	}

	return fmt.Sprintf("%s%s\n\n%s\n\n%s", header, info, joinLines(options), help)
}
