package matador

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
)

// ProgressScreen отображает экран прогресса загрузки
type ProgressScreen struct {
	viewport        viewport.Model
	progressBars    map[string]progress.Model
	tickerStates    map[string]*TickerState
	overallProgress progress.Model
	totalTickers    int
	completedCount  int
	errorCount      int
	loader          *loader.PriceLoader
	startTime       time.Time
}

// TickerState хранит состояние загрузки тикера
type TickerState struct {
	Name          string
	Stage         loader.LoaderStage
	Progress      int
	TotalDays     int
	LoadedDays    int
	LoadedCandles int   // кол-во загруженных свечей 1m
	RequestCount  int   // кол-во HTTP-запросов
	SkippedDays   int   // кол-во пропущенных дней
	Error         error
	lastUpdate    time.Time
}

// ProgressScreenStyle стили для экрана прогресса
var (
	ProgressTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("86")).
				Padding(0, 0, 1, 0)

	ProgressBarStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86"))

	ProgressBarCompleteStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("82"))

	StageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	NoDataStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")) // жёлтый

	SummaryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))
)

// NewProgressScreen создаёт новый экран прогресса
func NewProgressScreen(l *loader.PriceLoader, tickers []string) *ProgressScreen {
	progressBars := make(map[string]progress.Model)
	tickerStates := make(map[string]*TickerState)

	for _, t := range tickers {
		progressBars[t] = progress.New(
			progress.WithSolidFill("─"),
			progress.WithWidth(40),
		)
		tickerStates[t] = &TickerState{
			Name:       t,
			Stage:      loader.StageWaiting,
			Progress:   0,
			lastUpdate: time.Now(),
		}
	}

	overallProgress := progress.New(
		progress.WithSolidFill("█"),
		progress.WithWidth(50),
	)

	vp := viewport.New(150, 30)

	return &ProgressScreen{
		viewport:        vp,
		progressBars:    progressBars,
		tickerStates:    tickerStates,
		overallProgress: overallProgress,
		totalTickers:    len(tickers),
		loader:          l,
		startTime:       time.Now(),
	}
}

// Update обрабатывает обновления прогресса
func (p *ProgressScreen) Update(progress loader.LoaderProgress) {
	state, ok := p.tickerStates[progress.Ticker]
	if !ok {
		// Debug: тикер не найден
		if debug.IsEnabled() {
			debug.Log("ProgressScreen.Update: ticker not found: %s", progress.Ticker)
		}
		return
	}

	// Debug: логируем обновление
	if debug.IsEnabled() {
		debug.Log("ProgressScreen.Update: ticker=%s, stage=%s, progress=%d, loadedDays=%d",
			progress.Ticker, progress.Stage, progress.Progress, progress.LoadedDays)
	}

	// Сохраняем старое состояние для правильного подсчёта
	oldStage := state.Stage

	state.Stage = progress.Stage
	state.Progress = progress.Progress
	state.TotalDays = progress.TotalDays
	state.LoadedDays = progress.LoadedDays
	state.LoadedCandles = progress.LoadedCandles
	state.RequestCount = progress.RequestCount
	state.SkippedDays = progress.SkippedDays
	state.Error = progress.Error
	state.lastUpdate = time.Now()

	if progress.Stage == loader.StageDone && oldStage != loader.StageDone {
		p.completedCount++
	}
	if progress.Stage == loader.StageError && oldStage != loader.StageError {
		p.errorCount++
	}
}

// Render рендерит экран прогресса с 3 вертикальными секциями
func (p *ProgressScreen) Render() string {
	// Заголовок
	elapsed := time.Since(p.startTime)
	header := fmt.Sprintf("%s\nПрошло времени: %s\n\nОбщий прогресс: %d/%d тикеров (%d ошибок)\n%s\n",
		ProgressTitleStyle.Render("Загрузка цен"),
		elapsed.Round(time.Second),
		p.completedCount, p.totalTickers, p.errorCount,
		p.overallProgress.ViewAs(float64(p.completedCount)/float64(p.totalTickers)))

	// Разделяем тикеров на 3 группы
	successTickers := make([]string, 0)
	processingTickers := make([]string, 0)
	errorTickers := make([]string, 0)

	// Проверяем завершена ли загрузка
	isComplete := p.IsComplete()

	for ticker := range p.tickerStates {
		state := p.tickerStates[ticker]

		// Распределяем по статусу
		switch {
		case state.Stage == loader.StageDone && state.LoadedCandles > 0:
			// Успешно загружено — только в success
			successTickers = append(successTickers, ticker)
		case state.Stage == loader.StageDone && state.LoadedCandles == 0:
			// Нет данных — только в errors
			errorTickers = append(errorTickers, ticker)
		case state.Stage == loader.StageError:
			// Ошибка — только в errors
			errorTickers = append(errorTickers, ticker)
		case state.Stage == loader.StageWaiting, state.Stage == loader.StageDownloadingPrices,
			state.Stage == loader.StageCalculatingCandles, state.Stage == loader.StageCalculatingCandleNum:
			// В процессе — только в processing
			processingTickers = append(processingTickers, ticker)
		default:
			// Любой другой статус — в processin
			processingTickers = append(processingTickers, ticker)
		}

		// Если загрузка завершена — показываем ВСЕХ во ВСЕХ колонках
		if isComplete {
			successTickers = append(successTickers, ticker)
			processingTickers = append(processingTickers, ticker)
			errorTickers = append(errorTickers, ticker)
		}
	}

	// Сортируем
	sort.Strings(successTickers)
	sort.Strings(processingTickers)
	sort.Strings(errorTickers)

	// Всегда убираем дубликаты
	successTickers = uniqueStrings(successTickers)
	processingTickers = uniqueStrings(processingTickers)
	errorTickers = uniqueStrings(errorTickers)

	// 3 колонки
	colWidth := 35
	processingWidth := colWidth * 2
	successCol := p.renderColumn("✓ Загружено", successTickers, ProgressBarCompleteStyle)
	errorCol := p.renderColumn("✗ Ошибки/Нет данных", errorTickers, ErrorStyle)
	processingCol := p.renderColumn("⟳ В процессе", processingTickers, StageStyle)

	content := p.joinColumnsWithWidths([]string{successCol, errorCol, processingCol}, []int{colWidth, colWidth, processingWidth})

	return header + content
}

// renderColumn рендерит одну колонку
func (p *ProgressScreen) renderColumn(title string, tickers []string, style lipgloss.Style) string {
	var lines []string
	lines = append(lines, style.Render(title))
	lines = append(lines, style.Render(strings.Repeat("─", 20)))

	if len(tickers) == 0 {
		lines = append(lines, StageStyle.Render("(пусто)"))
	} else {
		for _, ticker := range tickers {
			state := p.tickerStates[ticker]
			lines = append(lines, p.renderTickerLine(ticker, state))
		}
	}

	return strings.Join(lines, "\n")
}

// joinColumns объединяет несколько колонок в одну строку
func (p *ProgressScreen) joinColumns(columns []string, colWidth int) string {
	return p.joinColumnsWithWidths(columns, []int{colWidth, colWidth, colWidth})
}

// joinColumnsWithWidths объединяет колонки с разной шириной для каждой
func (p *ProgressScreen) joinColumnsWithWidths(columns []string, colWidths []int) string {
	colLines := make([][]string, len(columns))
	maxLines := 0

	for i, col := range columns {
		colLines[i] = strings.Split(col, "\n")
		if len(colLines[i]) > maxLines {
			maxLines = len(colLines[i])
		}
	}

	var result []string
	for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
		var row []string
		for i := 0; i < len(columns); i++ {
			line := ""
			if lineIdx < len(colLines[i]) {
				line = colLines[i][lineIdx]
			}
			// Используем ширину конкретной колонки
			colWidth := colWidths[i]
			padding := colWidth - lipgloss.Width(line)
			if padding > 0 {
				line += strings.Repeat(" ", padding)
			}
			row = append(row, line)
		}
		result = append(result, strings.Join(row, " │ "))
	}

	return strings.Join(result, "\n")
}

// renderTickerLine рендерит строку с прогрессом тикера
func (p *ProgressScreen) renderTickerLine(ticker string, state *TickerState) string {
	bar := p.progressBars[ticker]

	stageText := p.stageToString(state.Stage)

	// Формируем инфо о свечах
	var candlesInfo string
	if state.LoadedCandles > 0 {
		candlesInfo = fmt.Sprintf(" (%d свечей, %d дн.", state.LoadedCandles, state.LoadedDays)
		// Добавляем инфо о запросах и пропущенных днях
		if state.SkippedDays > 0 {
			candlesInfo += fmt.Sprintf(", %d зап., %d проп.", state.RequestCount, state.SkippedDays)
		} else if state.RequestCount > 0 {
			candlesInfo += fmt.Sprintf(", %d зап.", state.RequestCount)
		}
		candlesInfo += ")"
	} else if state.Stage == loader.StageDone {
		// Нет свечей — жёлтый прочерк
		candlesInfo = NoDataStyle.Render(" (-)")
	}

	switch state.Stage {
	case loader.StageDone:
		return fmt.Sprintf("  %s %s%s", ticker, ProgressBarCompleteStyle.Render("✓"), candlesInfo)
	case loader.StageError:
		errMsg := ""
		if state.Error != nil {
			errMsg = " - " + state.Error.Error()
		}
		return fmt.Sprintf("  %s %s%s", ticker, ErrorStyle.Render("✗ Ошибка"), errMsg)
	case loader.StageWaiting:
		return fmt.Sprintf("  %s %s", ticker, StageStyle.Render("○ Ожидание..."))
	default:
		barView := bar.ViewAs(float64(state.Progress) / 100)
		return fmt.Sprintf("  %s %s %s%s", ticker, barView, StageStyle.Render(stageText), candlesInfo)
	}
}

// stageToString преобразует стадию в строку
func (p *ProgressScreen) stageToString(stage loader.LoaderStage) string {
	switch stage {
	case loader.StageWaiting:
		return "Ожидание"
	case loader.StageDownloadingPrices:
		return "Загрузка цен"
	case loader.StageCalculatingCandles:
		return "Расчёт свечей"
	case loader.StageCalculatingCandleNum:
		return "Расчёт номеров свечей"
	case loader.StageDone:
		return "Готово"
	case loader.StageError:
		return "Ошибка"
	default:
		return "Неизвестно"
	}
}

// HandleScroll обрабатывает навигацию (скролл)
func (p *ProgressScreen) HandleScroll(msg tea.KeyMsg) {
	switch msg.String() {
	case "up":
		p.viewport.ScrollUp(5)
	case "down":
		p.viewport.ScrollDown(5)
	case "pgup":
		p.viewport.ScrollUp(20)
	case "pgdown", "pgdn":
		p.viewport.ScrollDown(20)
	case "home":
		p.viewport.GotoTop()
	case "end":
		p.viewport.GotoBottom()
	}
}

// IsComplete проверяет завершена ли загрузка
func (p *ProgressScreen) IsComplete() bool {
	return p.completedCount+p.errorCount >= p.totalTickers
}

// CompletedCount возвращает количество завершённых тикеров
func (p *ProgressScreen) CompletedCount() int {
	return p.completedCount
}

// ErrorCount возвращает количество ошибок
func (p *ProgressScreen) ErrorCount() int {
	return p.errorCount
}

// TickerStates возвращает состояния тикеров
func (p *ProgressScreen) TickerStates() map[string]*TickerState {
	return p.tickerStates
}

// LoaderErrors возвращает ошибки загрузчика
func (p *ProgressScreen) LoaderErrors() []loader.LoaderError {
	return p.loader.Errors()
}

// uniqueStrings убирает дубликаты из среза
func uniqueStrings(s []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
