package matador

import (
	"context"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	"github.com/victor-diditskiy/finam-downloader/internal/console/menu"
	"github.com/victor-diditskiy/finam-downloader/internal/console/price_loader"
	"github.com/victor-diditskiy/finam-downloader/internal/console/sma"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_dates"
)

// Model состояние приложения
type Model struct {
	Screen             common.Screen
	Command            common.Command
	SelectedTickers    []string
	From               *time.Time
	To                 *time.Time
	LastLoadDate       *time.Time
	Progress           map[string]TickerProgress
	Result             *LoadResult
	Error              string
	AllTickers         []string
	MainMenu           *menu.MainMenu
	TickerScreen       *price_loader.TickerScreen
	ManualTickerScreen *ManualTickerScreen
	DatesScreen        *DatesScreen
	ManualDatesScreen  *ManualDatesScreen
	TradingDatesScreen *TradingDatesScreen
	ConfirmScreen      *ConfirmScreen
	ProgressScreen     *ProgressScreen
	ResultScreen       *ResultScreen
	Loader             *loader.PriceLoader
	TradingDateCalc    *trading_dates.Calculator
	SecuritiesStore    store.SecuritiesStoreInterface
	LoadStartTime      time.Time
	DebugMessages      []string
	debugCh            chan string
	TDCalcResult       *TDCalcResult // результат расчёта торговых дат
}

// TDCalcResult результат расчёта торговых дат
type TDCalcResult struct {
	Success bool
	Message string
}

// TickerProgress прогресс по тикеру
type TickerProgress struct {
	Stage    loader.LoaderStage
	Progress int
	Error    string
}

// LoadResult результат загрузки
type LoadResult struct {
	ProcessedTickers int
	ProcessedDays    int
	LoadedCandles    int
	Errors           map[string]error
}

// NewModel создает новую модель
func NewModel() *Model {
	m := &Model{
		Screen:     common.ScreenMainMenu,
		Progress:   make(map[string]TickerProgress),
		AllTickers: []string{},
		debugCh:    make(chan string, 100),
	}
	m.MainMenu = menu.NewMainMenu()
	m.TickerScreen = NewTickerScreen(m)
	m.ManualTickerScreen = NewManualTickerScreen(m, m.AllTickers)
	m.DatesScreen = NewDatesScreen(m)
	m.ManualDatesScreen = NewManualDatesScreen(m)
	m.TradingDatesScreen = NewTradingDatesScreen(m)
	return m
}

// NewModelWithLoader создает модель с тикерами и loader
func NewModelWithLoader(tickers []string, priceLoader *loader.PriceLoader) *Model {
	m := &Model{
		Screen:     common.ScreenMainMenu,
		Progress:   make(map[string]TickerProgress),
		AllTickers: tickers,
		Loader:     priceLoader,
		debugCh:    make(chan string, 100),
	}
	m.MainMenu = menu.NewMainMenu()
	m.TickerScreen = NewTickerScreen(m)
	m.ManualTickerScreen = NewManualTickerScreen(m, m.AllTickers)
	m.DatesScreen = NewDatesScreen(m)
	m.ManualDatesScreen = NewManualDatesScreen(m)
	m.TradingDatesScreen = NewTradingDatesScreen(m)
	return m
}

// NewModelWithTradingDates создает модель с calculator для торговых дат
func NewModelWithTradingDates(tickers []string, priceLoader *loader.PriceLoader, calc *trading_dates.Calculator) *Model {
	m := &Model{
		Screen:     common.ScreenMainMenu,
		Progress:   make(map[string]TickerProgress),
		AllTickers: tickers,
		Loader:     priceLoader,
		debugCh:    make(chan string, 100),
	}
	m.MainMenu = menu.NewMainMenu()
	m.TickerScreen = NewTickerScreen(m)
	m.ManualTickerScreen = NewManualTickerScreen(m, m.AllTickers)
	m.DatesScreen = NewDatesScreen(m)
	m.ManualDatesScreen = NewManualDatesScreen(m)
	m.TradingDatesScreen = NewTradingDatesScreen(m)
	m.TradingDateCalc = calc
	return m
}

// NewModelWithSecuritiesStore создает модель с securities store для загрузки тикеров
func NewModelWithSecuritiesStore(tickers []string, priceLoader *loader.PriceLoader, calc *trading_dates.Calculator, securitiesStore store.SecuritiesStoreInterface) *Model {
	m := NewModelWithTradingDates(tickers, priceLoader, calc)
	m.SecuritiesStore = securitiesStore
	return m
}

// Init инициализация
func (m *Model) Init() tea.Cmd {
	// Регистрируем функцию для debug сообщений через канал
	if debug.IsEnabled() {
		debug.SetMessageFunc(func(msg string) {
			select {
			case m.debugCh <- msg:
			default:
				// Канал полон, пропускаем
			}
		})
		// Возвращаем команду для мониторинга debug канала
		return m.watchDebugMessages()
	}
	return nil
}

// watchDebugMessages мониторит канал debug сообщений
func (m *Model) watchDebugMessages() tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-m.debugCh
		if !ok {
			return nil
		}
		return debugMsg(msg)
	}
}

// debugMsg тип сообщения для debug
type debugMsg string

// Update обновление модели
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Обрабатываем сообщения прогресса в первую очередь
	if progress, ok := msg.(loader.LoaderProgress); ok {
		return m.updateProgress(progress)
	}

	switch msg := msg.(type) {
	case debugMsg:
		m.DebugMessages = append(m.DebugMessages, string(msg))
		if len(m.DebugMessages) > 50 {
			m.DebugMessages = m.DebugMessages[len(m.DebugMessages)-50:]
		}
		return m, m.watchDebugMessages()
	case TDCalcResult:
		m.TDCalcResult = &msg
		return m, nil
	case sma.SMASelectedMsg:
		// Показываем сообщение "В разработке" и остаёмся в главном меню
		// Обработка в View
		return m, nil
	case tea.KeyMsg:
		// Обработка Escape для возврата в главное меню (кроме главного меню, прогресса и результата)
		if msg.Type == tea.KeyEscape && m.Screen != common.ScreenMainMenu && m.Screen != common.ScreenProgress && m.Screen != common.ScreenResult {
			m.resetForNewLoad()
			m.Screen = common.ScreenMainMenu
			m.Command = common.CommandNone
			return m, nil
		}
		switch m.Screen {
		case common.ScreenMainMenu:
			if m.MainMenu == nil {
				m.MainMenu = menu.NewMainMenu()
			}
			cmd := m.MainMenu.Update(msg, m)
			return m, cmd
		case common.ScreenTickers:
			return m.TickerScreen.Update(msg)
		case common.ScreenManualTickers:
			if m.ManualTickerScreen == nil || m.ManualTickerScreen.TickerCount() == 0 && len(m.AllTickers) > 0 {
				m.ManualTickerScreen = NewManualTickerScreen(m, m.AllTickers)
			}
			return m.ManualTickerScreen.Update(msg)
		case common.ScreenDates:
			return m.DatesScreen.Update(msg)
		case common.ScreenManualDates:
			return m.ManualDatesScreen.Update(msg)
		case common.ScreenTradingDates:
			return m.TradingDatesScreen.Update(msg)
		case common.ScreenPriceLoadingConfirm:
			if m.ConfirmScreen == nil {
				m.ConfirmScreen = NewConfirmScreen(m)
			}
			return m.ConfirmScreen.Update(msg)
		case common.ScreenProgress:
			return m.handleProgressScreenUpdate(msg)
		case common.ScreenResult:
			return m.updateResult(msg)
		}
	}
	return m, nil
}

// View отображение
func (m *Model) View() string {
	var content string
	switch m.Screen {
	case common.ScreenMainMenu:
		if m.MainMenu == nil {
			m.MainMenu = menu.NewMainMenu()
		}
		content = m.MainMenu.View()
	case common.ScreenTickers:
		content = m.TickerScreen.View()
	case common.ScreenManualTickers:
		content = m.ManualTickerScreen.View()
	case common.ScreenDates:
		content = m.DatesScreen.View()
	case common.ScreenManualDates:
		content = m.ManualDatesScreen.View()
	case common.ScreenTradingDates:
		content = m.TradingDatesScreen.View()
	case common.ScreenPriceLoadingConfirm:
		if m.ConfirmScreen != nil {
			content = m.ConfirmScreen.View()
		} else {
			content = "Подтверждение...\n"
		}
	case common.ScreenProgress:
		if m.ProgressScreen != nil {
			content = m.ProgressScreen.Render()
		} else {
			content = "Загрузка...\n"
		}
	case common.ScreenResult:
		if m.ResultScreen != nil {
			content = m.ResultScreen.Render()
		} else {
			content = "Результат недоступен\n"
		}
	default:
		content = "Неизвестный экран\n"
	}

	// Добавляем debug сообщения если есть
	if len(m.DebugMessages) > 0 && debug.IsEnabled() {
		debugStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Faint(true)
		content += "\n" + debugStyle.Render("--- DEBUG ---")
		for _, msg := range m.DebugMessages {
			content += "\n" + debugStyle.Render(msg)
		}
	}

	return content
}

// updateProgress обрабатывает обновления на экране прогресса
func (m *Model) updateProgress(msg loader.LoaderProgress) (tea.Model, tea.Cmd) {
	if debug.IsEnabled() {
		debug.Log("Model.updateProgress: ticker=%s, stage=%s, progress=%d",
			msg.Ticker, msg.Stage, msg.Progress)
	}
	if m.ProgressScreen != nil {
		m.ProgressScreen.Update(msg)
	}
	// Проверяем завершение
	if m.ProgressScreen != nil && m.ProgressScreen.IsComplete() {
		m.Screen = common.ScreenResult
		m.createResultScreen()
	}
	return m, m.watchProgress()
}

// handleProgressScreenUpdate обрабатывает обновления на экране прогресса
func (m *Model) handleProgressScreenUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Обработка скролла
		if m.ProgressScreen != nil {
			m.ProgressScreen.HandleScroll(msg)
		}
		// Обработка Escape для отмены
		if msg.Type == tea.KeyEscape {
			return m, nil
		}
	case ProgressTickMsg:
		// Таймер обновляет экран прогресса
		// Проверяем завершение
		if m.ProgressScreen != nil && m.ProgressScreen.IsComplete() {
			m.Screen = common.ScreenResult
			m.createResultScreen()
			return m, nil
		}
		return m, tickEvery(100*time.Millisecond)
	}
	return m, tickEvery(100*time.Millisecond)
}

// ProgressTickMsg сообщение таймера для обновления прогресса
type ProgressTickMsg struct{}

// tickEvery возвращает команду для периодического тика
func tickEvery(d time.Duration) tea.Cmd {
	return tea.Every(d, func(t time.Time) tea.Msg {
		return ProgressTickMsg{}
	})
}

// watchProgress возвращает команду для мониторинга прогресса загрузки
func (m *Model) watchProgress() tea.Cmd {
	if m.Loader == nil {
		return nil
	}
	return func() tea.Msg {
		// Неблокирующее чтение из канала прогресса
		select {
		case progress, ok := <-m.Loader.Progress():
			if debug.IsEnabled() {
				if !ok {
					debug.Log("watchProgress: channel closed")
				} else {
					debug.Log("watchProgress: got progress for %s, stage=%s", progress.Ticker, progress.Stage)
				}
			}
			if !ok {
				// Канал закрыт - загрузка завершена
				return nil
			}
			return progress
		default:
			// Канал пуст, не блокируем
			return nil
		}
	}
}

// updateResult обрабатывает обновления на экране результата
func (m *Model) updateResult(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, common.Keys.Back):
		// Возврат в главное меню
		m.resetForNewLoad()
		m.Screen = common.ScreenMainMenu
		m.Command = common.CommandNone
	case msg.Type == tea.KeyEscape:
		return m, tea.Quit
	}
	return m, nil
}

// resetForNewLoad сбрасывает состояние для новой загрузки
func (m *Model) resetForNewLoad() {
	m.SelectedTickers = nil
	m.From = nil
	m.To = nil
	m.Progress = make(map[string]TickerProgress)
	m.Result = nil
	m.Error = ""
	m.ProgressScreen = nil
	m.ResultScreen = nil
	m.ConfirmScreen = nil
	m.TDCalcResult = nil
}

// LoadAllTickers загружает все тикеры из SecuritiesStore
func (m *Model) LoadAllTickers() ([]string, error) {
	if m.SecuritiesStore == nil {
		// Если store не доступен, используем AllTickers
		return m.AllTickers, nil
	}

	securities, err := m.SecuritiesStore.GetSecurities(context.Background(), "Акции")
	if err != nil {
		return nil, err
	}

	var tickers []string
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}
	return tickers, nil
}

// SetScreen устанавливает текущий экран (реализует menu.ScreenSetter)
func (m *Model) SetScreen(screen common.Screen) {
	m.Screen = screen
}

// SetCommand устанавливает команду (реализует menu.ScreenSetter)
func (m *Model) SetCommand(cmd common.Command) {
	m.Command = cmd
}

// createResultScreen создаёт экран результатов
func (m *Model) createResultScreen() {
	if m.ProgressScreen == nil || m.Loader == nil {
		return
	}

	duration := time.Since(m.LoadStartTime)
	lastCandles1m := m.Loader.LastCandles1mCount()

	m.ResultScreen = NewResultScreen(
		m.ProgressScreen.CompletedCount(),
		m.ProgressScreen.ErrorCount(),
		len(m.SelectedTickers),
		m.Loader.Errors(),
		m.ProgressScreen.TickerStates(),
		duration,
		lastCandles1m,
	)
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
