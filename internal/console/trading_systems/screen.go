package trading_systems

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// Keys клавиши для экрана выбора ТС
var TradingSystemKeys = struct {
	Enter key.Binding
	Up    key.Binding
	Down  key.Binding
	Back  key.Binding
}{
	Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "подтвердить")),
	Up:    key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "вверх")),
	Down:  key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "вниз")),
	Back:  key.NewBinding(key.WithKeys("b", "q"), key.WithHelp("b/q", "назад")),
}

// TradingSystemScreenSetter интерфейс для установки экрана
type TradingSystemScreenSetter interface {
	SetScreen(screen common.Screen)
}

// TradingSystemItem элемент списка ТС
type TradingSystemItem struct {
	Name        trading_system.TradingSystemName
	DisplayName string
	Description string
}

// TradingSystemScreen экран выбора торговой системы
type TradingSystemScreen struct {
	selected           int
	items              []TradingSystemItem
	factory            interface {
		ListTradingSystems() map[trading_system.TradingSystemName]string
	}
	onSelect           func(ts trading_system.TradingSystemName)
	setter             TradingSystemScreenSetter
}

// NewTradingSystemScreen создаёт экран выбора ТС
func NewTradingSystemScreen(factory interface {
	ListTradingSystems() map[trading_system.TradingSystemName]string
}, onSelect func(ts trading_system.TradingSystemName)) *TradingSystemScreen {
	systems := factory.ListTradingSystems()

	items := make([]TradingSystemItem, 0, len(systems))
	for name, desc := range systems {
		items = append(items, TradingSystemItem{
			Name:        name,
			DisplayName: string(name),
			Description: desc,
		})
	}

	return &TradingSystemScreen{
		selected:  0,
		items:     items,
		factory:   factory,
		onSelect:  onSelect,
	}
}

// Update обрабатывает события
func (m *TradingSystemScreen) Update(msg tea.Msg, setter TradingSystemScreenSetter) tea.Cmd {
	m.setter = setter

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, TradingSystemKeys.Up):
			if m.selected > 0 {
				m.selected--
			}
		case key.Matches(msg, TradingSystemKeys.Down):
			if m.selected < len(m.items)-1 {
				m.selected++
			}
		case key.Matches(msg, TradingSystemKeys.Enter):
			if len(m.items) > 0 {
				selectedTS := m.items[m.selected].Name
				m.onSelect(selectedTS)
				setter.SetScreen(common.ScreenDates)
			}
		case key.Matches(msg, TradingSystemKeys.Back):
			setter.SetScreen(common.ScreenMainMenu)
		}
	}
	return nil
}

// View отображает экран
func (m *TradingSystemScreen) View() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	if len(m.items) == 0 {
		return fmt.Sprintf("%s\n\n%s\n\n%s",
			headerStyle.Render("Торговые системы"),
			lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Нет доступных торговых систем"),
			helpStyle.Render("b/q возврат в меню"),
		)
	}

	var options []string
	for i, item := range m.items {
		if i == m.selected {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", item.DisplayName)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", item.DisplayName)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s",
		headerStyle.Render("Выберите торговую систему"),
		joinLines(options),
		helpStyle.Render("↑↓ выбор, Enter подтвердить, b/q назад"),
	)
}

// Selected возвращает выбранный пункт
func (m *TradingSystemScreen) Selected() int {
	return m.selected
}

// SetSelected устанавливает выбранный пункт
func (m *TradingSystemScreen) SetSelected(idx int) {
	if idx >= 0 && idx < len(m.items) {
		m.selected = idx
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

// TradingSystemSelectedMsg сообщение о выборе ТС
type TradingSystemSelectedMsg struct {
	Name trading_system.TradingSystemName
}