package matador

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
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
			"Выбрать тип ЦБ (Акции/Фьючерсы)",
			"Загрузить по всем тикерам из Securities",
			"Выбрать тикеры вручную",
			"Рассчитать торговые даты",
			"Загрузить по instrument_type",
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
		limit := len(s.options) - 1
		if s.model.Command != common.CommandPriceLoad {
			limit--
		}
		s.selected = min(limit, s.selected+1)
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
	case 0: // Выбор типа инструмента
		s.model.SecurityTypeScreen = NewSecurityTypeScreen(s.model)
		s.model.Screen = common.ScreenSelectSecurityType
	case 1: // Все тикеры - загружаем из SecuritiesStore
		tickers, err := s.model.LoadAllTickers("Акции")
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
	case 2: // Ручной выбор
		s.model.Screen = common.ScreenManualTickers
	case 4:
		if s.model.Command == common.CommandPriceLoad {
			return s.model, s.model.openInstrumentGroups()
		}
	case 3: // Торговые даты
		s.model.Screen = common.ScreenTradingDates
	}
	return s.model, nil
}

// View отображение
func (s *TickerScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тикеры")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	// Формируем текст первого пункта меню с текущим выбором
	securityTypeText := "Акции"
	if s.model.SelectedSecurityType == exporter.Futures {
		securityTypeText = "Фьючерсы"
	} else if s.model.SelectedSecurityType == exporter.Index {
		securityTypeText = "Индексы"
	}
	option0 := fmt.Sprintf("Выбрать тип ЦБ (%s)", securityTypeText)

	options := []string{option0, "Загрузить по всем тикерам из Securities", "Выбрать тикеры вручную", "Рассчитать торговые даты"}

	if s.model.Command == common.CommandPriceLoad {
		options = append(options, "Загрузить по instrument_type")
	}
	var displayOptions []string
	for i, opt := range options {
		if i == s.selected {
			displayOptions = append(displayOptions, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", opt)))
		} else {
			displayOptions = append(displayOptions, common.InactiveStyle.Render(fmt.Sprintf("  %s", opt)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(displayOptions), help)
}
