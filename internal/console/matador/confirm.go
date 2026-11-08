package matador

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
)

// ConfirmScreen экран подтверждения запуска загрузки
type ConfirmScreen struct {
	model    *Model
	selected int // 0 = Да, 1 = Нет
	options  []string
}

// NewConfirmScreen создаёт экран подтверждения
func NewConfirmScreen(m *Model) *ConfirmScreen {
	options := []string{
		"Да",
		"Нет",
	}
	return &ConfirmScreen{
		model:    m,
		selected: 0,
		options:  options,
	}
}

// Update обновление
func (s *ConfirmScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Enter):
		return s.handleEnter()
	case key.Matches(msg, common.Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, common.Keys.Down):
		s.selected = min(len(s.options)-1, s.selected+1)
	case key.Matches(msg, common.Keys.Back):
		// Возврат в главное меню
		s.model.resetForNewLoad()
		s.model.Screen = common.ScreenMainMenu
		s.model.Command = common.CommandNone
	}
	return s.model, nil
}

// handleEnter обработка Enter
func (s *ConfirmScreen) handleEnter() (tea.Model, tea.Cmd) {
	switch s.selected {
	case 0: // Да - запускаем загрузку
		return s.startLoading()
	case 1: // Нет - возврат в главное меню
		s.model.resetForNewLoad()
		s.model.Screen = common.ScreenMainMenu
		s.model.Command = common.CommandNone
	}
	return s.model, nil
}

// startLoading запускает загрузку
func (s *ConfirmScreen) startLoading() (tea.Model, tea.Cmd) {
	if s.model.PriceProvider == nil || len(s.model.SelectedTickers) == 0 {
		s.model.Screen = common.ScreenResult
		return s.model, nil
	}

	from, to := s.model.From, s.model.To
	if from == nil || to == nil {
		s.model.Screen = common.ScreenResult
		return s.model, nil
	}

	// Пересоздаём loader с выбранным типом инструмента
	securityType := s.model.SelectedSecurityType
	if securityType == 0 {
		securityType = s.model.SelectedSecurityType
	}

	s.model.Loader = loader.NewLoader(
		s.model.SecuritiesStoreRef,
		s.model.PriceCandleStore,
		s.model.PriceProvider,
		securityType,
	)

	// Создаём экран прогресса
	s.model.ProgressScreen = NewProgressScreen(s.model.Loader, s.model.SelectedTickers)

	// Запускаем загрузку
	s.model.LoadStartTime = now()
	go func() {
		ctx := context.Background()
		_ = s.model.Loader.Load(ctx, s.model.SelectedTickers, *from, *to)
	}()

	// Переходим на экран прогресса
	s.model.Screen = common.ScreenProgress
	return s.model, s.model.watchProgress()
}

// View отображение
func (s *ConfirmScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Подтверждение запуска")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	var options []string
	for i, opt := range s.options {
		if i == s.selected {
			options = append(options, selectedDateStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			options = append(options, inactiveDateStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	// Формируем информацию о загрузке
	info := ""
	if s.model.From != nil && s.model.To != nil {
		info = fmt.Sprintf("Загрузка: %d тикеров\nПериод: %s - %s",
			len(s.model.SelectedTickers),
			s.model.From.Format("2006-01-02"),
			s.model.To.Format("2006-01-02"))
	}

	if s.model.instrumentGroups != nil {
		info = fmt.Sprintf("Тип ЦБ: %s\ninstrument_type: %s\n%s", s.model.supertype(), s.model.SelectedInstrumentType, info)
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s",
		header,
		info,
		strings.Join(options, "\n"),
		help,
	)
}
