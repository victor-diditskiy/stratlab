package trading_systems

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// TradingSystemConfirmKeys клавиши для экрана подтверждения
var TradingSystemConfirmKeys = struct {
	Enter key.Binding
	Up    key.Binding
	Down  key.Binding
	Back  key.Binding
}{
	Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "запустить")),
	Up:    key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "вверх")),
	Down:  key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "вниз")),
	Back:  key.NewBinding(key.WithKeys("b", "q"), key.WithHelp("b/q", "назад")),
}

// TradingSystemConfirmSetter интерфейс для установки экрана и запуска
type TradingSystemConfirmSetter interface {
	SetScreen(screen common.Screen)
	RunTradingSystem(name trading_system.TradingSystemName, config interface {
		Validate() error
		ToTradingConfig() (*trading_system.TradingConfig, error)
	})
}

// TradingSystemConfirmScreen экран подтверждения запуска ТС
type TradingSystemConfirmScreen struct {
	selected          int
	items             []string // "Запустить", "Назад"
	tradingSystemName trading_system.TradingSystemName
	setter            TradingSystemConfirmSetter
	// Параметры для запуска ТС
	From     *time.Time
	To       *time.Time
	Tickers  []string
}

// NewTradingSystemConfirmScreen создаёт экран подтверждения
func NewTradingSystemConfirmScreen(tsName trading_system.TradingSystemName) *TradingSystemConfirmScreen {
	return &TradingSystemConfirmScreen{
		selected:          0,
		items:             []string{"Запустить", "Назад"},
		tradingSystemName: tsName,
	}
}

// SetDates устанавливает даты и тикеры для ТС
func (m *TradingSystemConfirmScreen) SetDates(from, to *time.Time, tickers []string) {
	m.From = from
	m.To = to
	m.Tickers = tickers
}

// Update обрабатывает события
func (m *TradingSystemConfirmScreen) Update(msg tea.Msg, setter TradingSystemConfirmSetter) tea.Cmd {
	m.setter = setter

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, TradingSystemConfirmKeys.Up):
			if m.selected > 0 {
				m.selected--
			}
		case key.Matches(msg, TradingSystemConfirmKeys.Down):
			if m.selected < len(m.items)-1 {
				m.selected++
			}
		case key.Matches(msg, TradingSystemConfirmKeys.Enter):
			if m.selected == 0 {
				// Проверяем наличие дат
				if m.From == nil || m.To == nil {
					// Даты не установлены - пока не запускаем
					return nil
				}
				// Запуск ТС - будет обработан в model.go
				return func() tea.Msg { return TradingSystemSelectedMsg{Name: m.tradingSystemName} }
			} else {
				setter.SetScreen(common.ScreenTradingSystems)
			}
		case key.Matches(msg, TradingSystemConfirmKeys.Back):
			setter.SetScreen(common.ScreenTradingSystems)
		}
	}
	return nil
}

// View отображает экран
func (m *TradingSystemConfirmScreen) View() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	infoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("white"))

	// Формируем информацию о параметрах
	var params []string
	params = append(params, fmt.Sprintf("Торговая система: %s", m.tradingSystemName))

	if m.From != nil && m.To != nil {
		params = append(params, fmt.Sprintf("Период: %s — %s", m.From.Format("02.01.2006"), m.To.Format("02.01.2006")))
	}

	if len(m.Tickers) > 0 {
		tickersStr := joinStringsShort(m.Tickers, 5)
		params = append(params, fmt.Sprintf("Тикеры: %s", tickersStr))
	}

	var options []string
	for i, item := range m.items {
		if i == m.selected {
			options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", item)))
		} else {
			options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", item)))
		}
	}

	return fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s",
		headerStyle.Render("Подтверждение"),
		infoStyle.Render(joinLines(params)),
		joinLines(options),
		helpStyle.Render("↑↓ выбор, Enter подтвердить, b/q назад"),
	)
}

// Selected возвращает выбранный пункт
func (m *TradingSystemConfirmScreen) Selected() int {
	return m.selected
}

// SetSelected устанавливает выбранный пункт
func (m *TradingSystemConfirmScreen) SetSelected(idx int) {
	if idx >= 0 && idx < len(m.items) {
		m.selected = idx
	}
}

// TradingSystemRunMsg сообщение о запуске ТС
type TradingSystemRunMsg struct {
	Name trading_system.TradingSystemName
}

// joinStringsShort объединяет строки с ограничением на количество
func joinStringsShort(items []string, max int) string {
	count := len(items)
	if count <= max {
		return joinStrings(items)
	}
	return joinStrings(items[:max]) + fmt.Sprintf(" (+%d)", count-max)
}

func joinStrings(items []string) string {
	result := ""
	for i, s := range items {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}