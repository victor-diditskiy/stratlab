package matador

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/console/common"
	dividendsconsole "github.com/victor-diditskiy/finam-downloader/internal/console/dividends"
	"github.com/victor-diditskiy/finam-downloader/internal/console/menu"
	momentumconsole "github.com/victor-diditskiy/finam-downloader/internal/console/momentum"
	smaconsole "github.com/victor-diditskiy/finam-downloader/internal/console/sma"
	trading_systems "github.com/victor-diditskiy/finam-downloader/internal/console/trading_systems"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	momentumapp "github.com/victor-diditskiy/finam-downloader/internal/momentum"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
	smaapp "github.com/victor-diditskiy/finam-downloader/internal/sma"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_dates"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

// Model состояние приложения
type Model struct {
	InstrumentGroups       InstrumentGroupReader
	SelectedInstrumentType string
	instrumentGroups       *instrumentGroupScreen
	groupRequestID         uint64

	Screen               common.Screen
	Command              common.Command
	SelectedTickers      []string
	From                 *time.Time
	To                   *time.Time
	LastLoadDate         *time.Time
	Progress             map[string]TickerProgress
	Result               *LoadResult
	Error                string
	MainMenu             *menu.MainMenu
	TickerScreen         *TickerScreen
	ManualTickerScreen   *ManualTickerScreen
	DatesScreen          *DatesScreen
	ManualDatesScreen    *ManualDatesScreen
	TradingDatesScreen   *TradingDatesScreen
	SMAScreen            *SMAScreen
	MomentumScreen       *momentumconsole.MomentumScreen
	DividendScreen       *dividendsconsole.Screen
	DividendResult       *dividendsconsole.Result
	ConfirmScreen        *ConfirmScreen
	ProgressScreen       *ProgressScreen
	ResultScreen         *ResultScreen
	SecurityTypeScreen   *SecurityTypeScreen
	Loader               *loader.PriceLoader
	TradingDateCalc      *trading_dates.Calculator
	SecuritiesStore      store.SecuritiesStoreInterface
	DividendStore        store.DividendStore
	LoadStartTime        time.Time
	DebugMessages        []string
	debugCh              chan string
	TDCalcResult         *TDCalcResult // результат расчёта торговых дат
	SMACalculator        *smaapp.SMACalculator
	SMACalcResult        *SMACalcResult
	MomentumCalculator   momentumapp.MomentumCalculatorInterface
	SelectedSecurityType exporter.SecurityType // Выбранный тип инструмента
	PriceProvider        loader.PriceProvider  // Провайдер цен для пересоздания loader
	PriceCandleStore     store.PriceCandleStoreInterface
	SecuritiesStoreRef   store.SecuritiesStoreInterface
	// Trading Systems
	TSFactory                   *tsfactory.Factory
	TradingSystemsScreen        *trading_systems.TradingSystemScreen
	TradingSystemsConfirmScreen *trading_systems.TradingSystemConfirmScreen
	TSFrom                      *time.Time
	TSTo                        *time.Time
	TSDeals                     interface{} // []*deals.Deal — результат выполнения ТС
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

// NewModel создает новую модель со всеми зависимостями
func NewModel(
	priceLoader *loader.PriceLoader,
	tradingDateCalc *trading_dates.Calculator,
	securitiesStore store.SecuritiesStoreInterface,
	smaCalculator *smaapp.SMACalculator,
	momentumCalculator momentumapp.MomentumCalculatorInterface,
	dividendStore store.DividendStore,
	tsFactory *tsfactory.Factory,
	priceCandleStore store.PriceCandleStoreInterface,
	priceProvider loader.PriceProvider,
) *Model {
	m := &Model{
		Screen:               common.ScreenMainMenu,
		Progress:             make(map[string]TickerProgress),
		Loader:               priceLoader,
		SecuritiesStore:      securitiesStore,
		DividendStore:        dividendStore,
		PriceProvider:        priceProvider,
		PriceCandleStore:     priceCandleStore,
		SecuritiesStoreRef:   securitiesStore,
		SelectedSecurityType: exporter.Shares, // По умолчанию акции
		TradingDateCalc:      tradingDateCalc,
		SMACalculator:        smaCalculator,
		MomentumCalculator:   momentumCalculator,
		TSFactory:            tsFactory,
		debugCh:              make(chan string, 100),
	}
	m.MainMenu = menu.NewMainMenu()
	m.TickerScreen = NewTickerScreen(m)
	m.ManualTickerScreen = NewManualTickerScreen(m, nil) // тикеры загрузятся при открытии экрана
	m.DatesScreen = NewDatesScreen(m)
	m.ManualDatesScreen = NewManualDatesScreen(m)
	m.TradingDatesScreen = NewTradingDatesScreen(m)
	m.SMAScreen = NewSMAScreen(m)
	m.MomentumScreen = momentumconsole.NewMomentumScreen(m)
	m.DividendScreen = dividendsconsole.NewScreen(&dividendsconsole.Model{
		DividendStore:    dividendStore,
		Securities:       securitiesStore,
		PriceCandleStore: priceCandleStore,
	})
	m.SecurityTypeScreen = NewSecurityTypeScreen(m)
	// Создаём экран выбора ТС
	if tsFactory != nil {
		m.TradingSystemsScreen = trading_systems.NewTradingSystemScreen(tsFactory, func(ts trading_system.TradingSystemName) {
			m.TradingSystemsConfirmScreen = trading_systems.NewTradingSystemConfirmScreen(ts)
			// Передаём текущие даты из модели
			if m.From != nil && m.To != nil {
				m.TradingSystemsConfirmScreen.SetDates(m.From, m.To, m.SelectedTickers)
			}
		})
	}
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
	case instrumentGroupResult:
		return m.acceptInstrumentGroups(msg)
	case debugMsg:
		m.DebugMessages = append(m.DebugMessages, string(msg))
		if len(m.DebugMessages) > 50 {
			m.DebugMessages = m.DebugMessages[len(m.DebugMessages)-50:]
		}
		return m, m.watchDebugMessages()
	case TDCalcResult:
		m.TDCalcResult = &msg
		return m, nil
	case smaconsole.SMASelectedMsg:
		// Переход на экран SMA
		m.Screen = common.ScreenSMA
		return m, nil
	case SMACalcResult:
		m.SMACalcResult = &msg
		return m, nil
	case dividendsconsole.Result:
		// Сохраняем результат в модель и обновляем экран (как SMACalcResult)
		m.DividendResult = &msg
		if m.DividendScreen != nil {
			m.DividendScreen.SetResult(&msg)
		}
		return m, nil
	case dividendsconsole.GoToMainMenuMsg:
		m.resetForNewLoad()
		m.Screen = common.ScreenMainMenu
		m.Command = common.CommandNone
		return m, nil
	case trading_systems.TradingSystemSelectedMsg:
		// Запуск торговой системы при подтверждении
		if m.TSFactory != nil && m.From != nil && m.To != nil {
			tickers := m.SelectedTickers
			if len(tickers) == 0 {
				supertype := "Акции"
				if m.SelectedSecurityType == exporter.Futures {
					supertype = "Фьючерсы"
				} else if m.SelectedSecurityType == exporter.Index {
					supertype = "Индексы"
				}
				tickers, _ = m.LoadAllTickers(supertype)
			}
			// Выбираем торговую систему и запускаем
			factoryWithTS, err := m.TSFactory.WithTradingSystem(msg.Name)
			if err != nil {
				m.Error = fmt.Sprintf("Ошибка выбора ТС: %v", err)
			} else {
				deals, _, err := factoryWithTS.Execute(context.Background())
				if err != nil {
					m.Error = fmt.Sprintf("Ошибка запуска ТС: %v", err)
				} else {
					m.TSDeals = deals
				}
			}
		}
		return m, nil
	case tea.KeyMsg:
		// Обработка Escape для возврата в главное меню (кроме главного меню, прогресса, результата и Momentum)
		if msg.Type == tea.KeyEscape && m.Screen != common.ScreenMainMenu && m.Screen != common.ScreenProgress && m.Screen != common.ScreenResult && m.Screen != common.ScreenMomentum {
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
		case common.ScreenInstrumentGroups:
			return m.updateInstrumentGroups(msg)
		case common.ScreenTickers:
			return m.TickerScreen.Update(msg)
		case common.ScreenSelectSecurityType:
			return m.SecurityTypeScreen.Update(msg)
		case common.ScreenManualTickers:
			if m.ManualTickerScreen == nil || m.ManualTickerScreen.TickerCount() == 0 {
				// Ленивая загрузка тикеров при первом обращении
				supertype := "Акции"
				if m.SelectedSecurityType == exporter.Futures {
					supertype = "Фьючерсы"
				} else if m.SelectedSecurityType == exporter.Index {
					supertype = "Индексы"
				}
				tickers, _ := m.LoadAllTickers(supertype)
				m.ManualTickerScreen = NewManualTickerScreen(m, tickers)
			}
			return m.ManualTickerScreen.Update(msg)
		case common.ScreenDates:
			return m.DatesScreen.Update(msg)
		case common.ScreenManualDates:
			return m.ManualDatesScreen.Update(msg)
		case common.ScreenTradingDates:
			return m.TradingDatesScreen.Update(msg)
		case common.ScreenSMA:
			updated, cmd := m.SMAScreen.Update(msg)
			if updated != nil {
				m.SMAScreen = updated.(*SMAScreen)
			}
			return m, cmd
		case common.ScreenMomentum:
			updated, cmd := m.MomentumScreen.Update(msg)
			if updated != nil {
				m.MomentumScreen = updated.(*momentumconsole.MomentumScreen)
			}
			m.Screen = m.MomentumScreen.GetScreen()
			m.Command = m.MomentumScreen.GetCommand()
			return m, cmd
		case common.ScreenDividends:
			updated, cmd := m.DividendScreen.Update(msg)
			if updated != nil {
				m.DividendScreen = updated.(*dividendsconsole.Screen)
			}
			return m, cmd
		case common.ScreenPriceLoadingConfirm:
			if m.ConfirmScreen == nil {
				m.ConfirmScreen = NewConfirmScreen(m)
			}
			return m.ConfirmScreen.Update(msg)
		case common.ScreenProgress:
			return m.handleProgressScreenUpdate(msg)
		case common.ScreenResult:
			return m.updateResult(msg)
		case common.ScreenTradingSystems:
			// Создаём экран при первом Update (до первого KeyMsg)
			if m.TradingSystemsScreen == nil && m.TSFactory != nil {
				m.TradingSystemsScreen = trading_systems.NewTradingSystemScreen(m.TSFactory, func(ts trading_system.TradingSystemName) {
					m.TradingSystemsConfirmScreen = trading_systems.NewTradingSystemConfirmScreen(ts)
				})
			}
			if m.TradingSystemsScreen != nil {
				cmd := m.TradingSystemsScreen.Update(msg, m)
				return m, cmd
			}
			return m, nil
		case common.ScreenTradingSystemsConfirm:
			if m.TradingSystemsConfirmScreen != nil {
				// Обновляем даты при входе на экран подтверждения
				if m.From != nil && m.To != nil {
					m.TradingSystemsConfirmScreen.SetDates(m.From, m.To, m.SelectedTickers)
				}
				cmd := m.TradingSystemsConfirmScreen.Update(msg, m)
				return m, cmd
			}
			return m, nil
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
	case common.ScreenInstrumentGroups:
		content = m.instrumentGroupsView()
	case common.ScreenTickers:
		content = m.TickerScreen.View()
	case common.ScreenSelectSecurityType:
		if m.SecurityTypeScreen != nil {
			content = m.SecurityTypeScreen.View()
		} else {
			content = "Выбор типа инструмента...\n"
		}
	case common.ScreenManualTickers:
		content = m.ManualTickerScreen.View()
	case common.ScreenDates:
		content = m.DatesScreen.View()
	case common.ScreenManualDates:
		content = m.ManualDatesScreen.View()
	case common.ScreenTradingDates:
		content = m.TradingDatesScreen.View()
	case common.ScreenSMA:
		if m.SMAScreen != nil {
			content = m.SMAScreen.View()
		} else {
			content = "Загрузка SMA...\n"
		}
	case common.ScreenMomentum:
		if m.MomentumScreen != nil {
			content = m.MomentumScreen.View()
		} else {
			content = "Загрузка Momentum...\n"
		}
	case common.ScreenDividends:
		if m.DividendScreen != nil {
			content = m.DividendScreen.View()
		} else {
			content = "Загрузка дивидендов...\n"
		}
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
	case common.ScreenTradingSystems:
		if m.TradingSystemsScreen != nil {
			content = m.TradingSystemsScreen.View()
		} else {
			content = "Загрузка списка ТС...\n"
		}
	case common.ScreenTradingSystemsConfirm:
		if m.TradingSystemsConfirmScreen != nil {
			content = m.TradingSystemsConfirmScreen.View()
		} else {
			content = "Подтверждение ТС...\n"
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
		return m, tickEvery(100 * time.Millisecond)
	}
	return m, tickEvery(100 * time.Millisecond)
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
		// Блокирующее чтение — ждём данных из канала
		progress, ok := <-m.Loader.Progress()
		if debug.IsEnabled() {
			if !ok {
				debug.Log("watchProgress: channel closed")
			} else {
				debug.Log("watchProgress: got progress for %s, stage=%s", progress.Ticker, progress.Stage)
			}
		}
		if !ok {
			// Канал закрыт — загрузка завершена
			return nil
		}
		return progress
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
	if m.TickerScreen != nil {
		m.TickerScreen.selected = 0
	}
	m.leaveInstrumentGroups()
	m.clearLoadSelection()
}

// clearLoadSelection сбрасывает данные запуска, сохраняя курсор экрана групп.
func (m *Model) clearLoadSelection() {
	m.LastLoadDate = nil
	m.ManualTickerScreen = nil
	m.ManualDatesScreen = NewManualDatesScreen(m)
	m.DatesScreen = NewDatesScreen(m)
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
	m.SMACalcResult = nil
}

// LoadAllTickers загружает все тикеры из SecuritiesStore
func (m *Model) LoadAllTickers(securityType string) ([]string, error) {
	if m.SecuritiesStore == nil {
		return nil, nil
	}

	securities, err := m.SecuritiesStore.GetSecurities(context.Background(), securityType)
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

// RunTradingSystem запускает торговую систему
func (m *Model) RunTradingSystem(name trading_system.TradingSystemName, configPath string) {
	// TODO: implement TS execution
}

// GetMomentumCalculator возвращает калькулятор momentum
func (m *Model) GetMomentumCalculator() momentumapp.MomentumCalculatorInterface {
	return m.MomentumCalculator
}

// createResultScreen создаёт экран результатов
func (m *Model) createResultScreen() {
	if m.ProgressScreen == nil || m.Loader == nil {
		return
	}

	duration := time.Since(m.LoadStartTime)
	lastCandles1m := m.Loader.LastCandles1mCount()

	// Подсчитываем общее кол-во запросов и пропущенных дней
	totalRequestCount := 0
	totalSkippedDays := 0
	for _, state := range m.ProgressScreen.TickerStates() {
		totalRequestCount += state.RequestCount
		totalSkippedDays += state.SkippedDays
	}

	m.ResultScreen = NewResultScreen(
		m.ProgressScreen.CompletedCount(),
		m.ProgressScreen.ErrorCount(),
		len(m.SelectedTickers),
		m.Loader.Errors(),
		m.ProgressScreen.TickerStates(),
		duration,
		lastCandles1m,
		totalRequestCount,
		totalSkippedDays,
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
