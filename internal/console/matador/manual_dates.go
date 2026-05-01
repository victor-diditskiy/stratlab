package matador

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
)

// ManualDatesScreen экран ручного ввода дат
type ManualDatesScreen struct {
	model      *Model
	step       int // 0: from, 1: to, 2: confirm
	input      string
	fromDate   string
	toDate     string
	errorMsg   string
}

// NewManualDatesScreen создает экран ручного ввода дат
func NewManualDatesScreen(m *Model) *ManualDatesScreen {
	return &ManualDatesScreen{
		model: m,
		step:  0,
		input: "",
	}
}

// Update обновление
func (s *ManualDatesScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Back):
		s.model.Screen = common.ScreenDates
		s.step = 0
		s.input = ""
		s.errorMsg = ""
	case key.Matches(msg, common.Keys.Enter):
		s.errorMsg = ""
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Backspace):
		if len(s.input) > 0 {
			s.input = s.input[:len(s.input)-1]
		}
	default:
		// Обработка ввода цифр и дефизов
		if len(msg.Runes) > 0 {
			r := msg.Runes[0]
			if (r >= '0' && r <= '9') || r == '-' {
				s.input += string(r)
			}
		}
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *ManualDatesScreen) handleEnter() (tea.Model, tea.Cmd) {
	switch s.step {
	case 0: // Ввод from
		// Валидация даты
		if !s.isValidDate(s.input) {
			s.errorMsg = "Неверный формат даты. Используйте YYYY-MM-DD"
			return s.model, nil
		}
		s.fromDate = s.input
		s.step = 1
		s.input = ""
	case 1: // Ввод to
		// Валидация даты
		if !s.isValidDate(s.input) {
			s.errorMsg = "Неверный формат даты. Используйте YYYY-MM-DD"
			return s.model, nil
		}
		s.toDate = s.input
		s.step = 2
		s.input = ""
	case 2: // Подтверждение - переходим на экран подтверждения
		from, to, err := s.parseDateRange()
		if err != nil {
			s.errorMsg = err.Error()
			s.step = 0
			s.input = ""
			s.fromDate = ""
			s.toDate = ""
			return s.model, nil
		}
		// to включается полностью (до 23:59:59)
		to = to.AddDate(0, 0, 1).Add(-time.Second)
		s.model.From = &from
		s.model.To = &to
		s.model.Screen = common.ScreenPriceLoadingConfirm
		s.model.ConfirmScreen = NewConfirmScreen(s.model)
	}
	return s.model, nil
}

// isValidDate проверяет формат даты (YYYY-MM-DD)
func (s *ManualDatesScreen) isValidDate(dateStr string) bool {
	if len(dateStr) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", dateStr)
	return err == nil
}

// parseDateRange парсит диапазон дат и выполняет валидацию
func (s *ManualDatesScreen) parseDateRange() (time.Time, time.Time, error) {
	from, err := time.Parse("2006-01-02", s.fromDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("неверная дата ОТ: %s", s.fromDate)
	}

	to, err := time.Parse("2006-01-02", s.toDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("неверная дата ДО: %s", s.toDate)
	}

	// Валидация: from не позже to
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("дата ОТ не может быть позже даты ДО")
	}

	today := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)
	// Валидация: даты не в будущем
	if to.After(today) {
		return time.Time{}, time.Time{}, fmt.Errorf("дата не может быть в будущем")
	}

	return from, to, nil
}

// View отображение
func (s *ManualDatesScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Введите диапазон дат")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("ввод, Enter след, B/Q назад")

	var prompt string
	var value string
	switch s.step {
	case 0:
		prompt = "Дата ОТ (YYYY-MM-DD):"
		value = s.input
	case 1:
		prompt = "Дата ДО (YYYY-MM-DD):"
		value = s.input
	case 2:
		prompt = "Подтвердите (Enter):"
		value = ""
	}

	lines := []string{header, ""}

	// Показываем введённые даты
	if s.step >= 1 && s.fromDate != "" {
		lines = append(lines, fmt.Sprintf("ОТ: %s", s.fromDate))
	}
	if s.step >= 2 && s.toDate != "" {
		lines = append(lines, fmt.Sprintf("ДО: %s", s.toDate))
	}

	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%s %s", prompt, value))
	lines = append(lines, "")

	// Показываем ошибку если есть
	if s.errorMsg != "" {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		lines = append(lines, errorStyle.Render(s.errorMsg))
		lines = append(lines, "")
	}

	lines = append(lines, help)

	return fmt.Sprintf("%s", joinLines(lines))
}