package menu

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/console/sma"
)

// Keys клавиши для меню (только навигация)
var Keys = struct {
	Enter key.Binding
	Up    key.Binding
	Down  key.Binding
}{
	Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "подтвердить")),
	Up:    key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "вверх")),
	Down:  key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "вниз")),
}

// ScreenSetter интерфейс для установки экрана
type ScreenSetter interface {
	SetScreen(screen common.Screen)
	SetCommand(cmd common.Command)
}

// MainMenuItem пункт главного меню
type MainMenuItem struct {
	Label    string
	Command  common.Command
}

// MainMenu экран главного меню
type MainMenu struct {
	selected int
	items    []MainMenuItem
}

// NewMainMenu создаёт главное меню
func NewMainMenu() *MainMenu {
	return &MainMenu{
		selected: 0,
		items: []MainMenuItem{
			{Label: "Загрузка цен", Command: common.CommandPriceLoad},
			{Label: "Расчёт SMA", Command: common.CommandSMA},
			{Label: "Расчёт Momentum", Command: common.CommandMomentum},
			{Label: "Расчёт торговых дат", Command: common.CommandTradingDates},
			{Label: "Загрузка дивидендов", Command: common.CommandLoadPlannedDividends},
			{Label: "Торговые системы", Command: common.CommandTradingSystems},
		},
	}
}

// Update обрабатывает события
func (m *MainMenu) Update(msg tea.Msg, setter ScreenSetter) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Up):
			if m.selected > 0 {
				m.selected--
			}
		case key.Matches(msg, Keys.Down):
			if m.selected < len(m.items)-1 {
				m.selected++
			}
		case key.Matches(msg, Keys.Enter):
			selectedCommand := m.items[m.selected].Command
			setter.SetCommand(selectedCommand)

			switch selectedCommand {
			case common.CommandPriceLoad:
				setter.SetScreen(common.ScreenTickers)
			case common.CommandSMA:
				// Заглушка - показываем сообщение
				return func() tea.Msg { return sma.SMASelectedMsg{} }
			case common.CommandMomentum:
				setter.SetScreen(common.ScreenMomentum)
			case common.CommandTradingDates:
				setter.SetScreen(common.ScreenTradingDates)
			case common.CommandLoadPlannedDividends:
				setter.SetScreen(common.ScreenDividends)
			case common.CommandTradingSystems:
				setter.SetScreen(common.ScreenTradingSystems)
			}
		case msg.Type == tea.KeyEscape:
			return tea.Quit
		}
	}
	return nil
}

// View отображает меню
func (m *MainMenu) View() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	var options []string
	for i, item := range m.items {
		if i == m.selected {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", item.Label)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", item.Label)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s",
		headerStyle.Render("Главное меню"),
		joinLines(options),
		helpStyle.Render("↑↓ выбор, Enter подтвердить, Esc выход"),
	)
}

// Selected возвращает выбранный пункт меню
func (m *MainMenu) Selected() int {
	return m.selected
}

// SetSelected устанавливает выбранный пункт
func (m *MainMenu) SetSelected(idx int) {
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