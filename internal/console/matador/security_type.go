package matador

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

type securityTypeOption struct {
	value exporter.SecurityType
	label string
}

var securityTypeOptions = []securityTypeOption{
	{value: exporter.Shares, label: "Акции"},
	{value: exporter.Futures, label: "Фьючерсы"},
	{value: exporter.Index, label: "Индексы"},
}

// SecurityTypeScreen позволяет выбрать тип инструмента для загрузки и расчётов.
type SecurityTypeScreen struct {
	model    *Model
	selected int
}

// NewSecurityTypeScreen создаёт экран выбора типа инструмента.
func NewSecurityTypeScreen(model *Model) *SecurityTypeScreen {
	screen := &SecurityTypeScreen{model: model}
	for i, option := range securityTypeOptions {
		if option.value == model.SelectedSecurityType {
			screen.selected = i
			break
		}
	}
	return screen
}

// Update обрабатывает клавиши выбора типа инструмента.
func (s *SecurityTypeScreen) Update(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Up):
		s.selected = max(0, s.selected-1)
	case key.Matches(msg, common.Keys.Down):
		s.selected = min(len(securityTypeOptions)-1, s.selected+1)
	case key.Matches(msg, common.Keys.Enter):
		s.model.SelectedSecurityType = securityTypeOptions[s.selected].value
		s.model.Screen = common.ScreenTickers
	case key.Matches(msg, common.Keys.Back):
		s.model.Screen = common.ScreenTickers
	}
	return s.model, nil
}

// View отображает доступные типы инструментов.
func (s *SecurityTypeScreen) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Выберите тип инструмента")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

	options := make([]string, 0, len(securityTypeOptions))
	for i, option := range securityTypeOptions {
		if i == s.selected {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", option.label)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", option.label)))
		}
	}
	return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(options), help)
}
