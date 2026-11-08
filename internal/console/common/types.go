package common

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

// Screen тип экрана
type Screen int

const (
	ScreenMainMenu              Screen = iota // Главное меню
	ScreenTickers                             // Выбор тикеров
	ScreenManualTickers                       // Ручной выбор тикеров
	ScreenDates                               // Выбор дат
	ScreenManualDates                         // Ручной выбор дат
	ScreenTradingDates                        // Расчёт торговых дат
	ScreenSMA                                 // Расчёт SMA
	ScreenMomentum                            // Расчёт Momentum
	ScreenPriceLoadingConfirm                 // Подтверждение загрузки цен
	ScreenProgress                            // Экран прогресса загрузки
	ScreenResult                              // Экран результата загрузки
	ScreenDividends                           // Загрузка дивидендов
	ScreenTradingSystems                      // Выбор торговой системы
	ScreenTradingSystemsDates                 // Выбор дат для ТС
	ScreenTradingSystemsConfirm               // Подтверждение запуска ТС
	ScreenSelectSecurityType                  // Выбор типа инструмента (акции/фьючерсы)
	ScreenInstrumentGroups                    // Выбор instrument_type для загрузки цен
)

// Command команда, выбранная в главном меню
type Command int

const (
	CommandNone Command = iota
	CommandPriceLoad
	CommandSMA
	CommandMomentum
	CommandTradingDates
	CommandLoadPlannedDividends
	CommandTradingSystems
)

// Keys клавиши
var Keys = struct {
	Enter     key.Binding
	Up        key.Binding
	Down      key.Binding
	Back      key.Binding
	Backspace key.Binding
	Toggle    key.Binding
}{
	Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "подтвердить")),
	Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "вверх")),
	Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "вниз")),
	Back:      key.NewBinding(key.WithKeys("b", "q"), key.WithHelp("b/q", "назад")),
	Backspace: key.NewBinding(key.WithKeys("backspace"), key.WithHelp("backspace", "удалить")),
	Toggle:    key.NewBinding(key.WithKeys("x", "s"), key.WithHelp("x/s", "выбор/снять")),
}

// Стили для экранов
var (
	SelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	InactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)
