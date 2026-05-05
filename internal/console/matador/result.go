package matador

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
)

// ResultScreen отображает экран результатов загрузки
type ResultScreen struct {
	completedCount    int
	errorCount        int
	totalCount        int
	errors            []loader.LoaderError
	tickerStates      map[string]*TickerState
	duration          time.Duration
	lastCandles1m     int
	totalRequestCount int // общее кол-во HTTP-запросов
	totalSkippedDays  int // общее кол-во пропущенных дней
}

// ResultScreenStyle стили для экрана результатов
var (
	ResultTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("82")).
				Padding(0, 0, 1, 0)

	ResultErrorTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("196")).
				Padding(0, 0, 1, 0)

	ResultItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))

	ResultErrorItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196"))

	ResultStatsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))

	ResultHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
)

// NewResultScreen создаёт новый экран результатов
func NewResultScreen(
	completedCount int,
	errorCount int,
	totalCount int,
	errors []loader.LoaderError,
	tickerStates map[string]*TickerState,
	duration time.Duration,
	lastCandles1m int,
	totalRequestCount int,
	totalSkippedDays int,
) *ResultScreen {
	return &ResultScreen{
		completedCount:    completedCount,
		errorCount:        errorCount,
		totalCount:        totalCount,
		errors:            errors,
		tickerStates:      tickerStates,
		duration:          duration,
		lastCandles1m:     lastCandles1m,
		totalRequestCount: totalRequestCount,
		totalSkippedDays:  totalSkippedDays,
	}
}

// Render рендерит экран результатов
func (r *ResultScreen) Render() string {
	var lines []string

	// Заголовок
	if r.errorCount == 0 {
		lines = append(lines, ResultTitleStyle.Render("Загрузка завершена успешно"))
	} else {
		lines = append(lines, ResultErrorTitleStyle.Render("Загрузка завершена с ошибками"))
	}

	lines = append(lines, "")
	lines = append(lines, r.renderStats())
	lines = append(lines, "")

	// Детали по тикерам
	lines = append(lines, r.renderTickerDetails())

	// Ошибки
	if len(r.errors) > 0 {
		lines = append(lines, "")
		lines = append(lines, ResultErrorTitleStyle.Render("Ошибки:"))
		lines = append(lines, r.renderErrors())
	}

	// Подсказка
	lines = append(lines, "")
	lines = append(lines, ResultHelpStyle.Render("B/Q - главная, Esc - выход"))

	return strings.Join(lines, "\n")
}

// renderStats рендерит статистику
func (r *ResultScreen) renderStats() string {
	successCount := r.completedCount
	successPercent := 0
	if r.totalCount > 0 {
		successPercent = (successCount * 100) / r.totalCount
	}

	stats := fmt.Sprintf(`
Статистика:
  Успешно: %d/%d (%d%%)
  Ошибки: %d
  Время: %s
  Свечей 1m: %d
  Запросов: %d
  Пропущено дней: %d`,
		successCount,
		r.totalCount,
		successPercent,
		r.errorCount,
		r.duration.Round(time.Second),
		r.lastCandles1m,
		r.totalRequestCount,
		r.totalSkippedDays,
	)

	return stats
}

// renderTickerDetails рендерит детали по тикерам
func (r *ResultScreen) renderTickerDetails() string {
	var lines []string
	lines = append(lines, "Детали:")

	// Сортируем тикеры по алфавиту
	sortedTickers := make([]string, 0, len(r.tickerStates))
	for ticker := range r.tickerStates {
		sortedTickers = append(sortedTickers, ticker)
	}
	for i := 0; i < len(sortedTickers)-1; i++ {
		for j := i + 1; j < len(sortedTickers); j++ {
			if sortedTickers[i] > sortedTickers[j] {
				sortedTickers[i], sortedTickers[j] = sortedTickers[j], sortedTickers[i]
			}
		}
	}

	for _, ticker := range sortedTickers {
		state := r.tickerStates[ticker]
		if state.Stage == loader.StageDone {
			var details string
			if state.LoadedCandles > 0 {
				details = fmt.Sprintf(" %s (%d свечей, %d дн.)", ResultItemStyle.Render("✓"), state.LoadedCandles, state.LoadedDays)
			} else {
				details = ResultItemStyle.Render(" ✓ (нет данных)")
			}
			lines = append(lines, fmt.Sprintf("  %s%s", ticker, details))
		} else if state.Stage == loader.StageError {
			errMsg := ""
			if state.Error != nil {
				errMsg = " - " + state.Error.Error()
			}
			lines = append(lines, fmt.Sprintf("  %s %s%s", ticker, ResultErrorItemStyle.Render("✗"), errMsg))
		}
	}

	return strings.Join(lines, "\n")
}

// renderErrors рендерит ошибки
func (r *ResultScreen) renderErrors() string {
	var lines []string

	for _, err := range r.errors {
		lines = append(lines, fmt.Sprintf("  %s: %s", err.Ticker, err.Error))
	}

	return strings.Join(lines, "\n")
}

// CompletedCount возвращает количество успешно загруженных тикеров
func (r *ResultScreen) CompletedCount() int {
	return r.completedCount
}

// ErrorCount возвращает количество ошибок
func (r *ResultScreen) ErrorCount() int {
	return r.errorCount
}

// HasErrors проверяет есть ли ошибки
func (r *ResultScreen) HasErrors() bool {
	return r.errorCount > 0
}

// Duration возвращает продолжительность загрузки
func (r *ResultScreen) Duration() time.Duration {
	return r.duration
}

// LastCandles1m возвращает количество загруженных свечей 1m
func (r *ResultScreen) LastCandles1m() int {
	return r.lastCandles1m
}