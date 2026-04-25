package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	statusWaitingForStart = "⏳"
	statusInProgress      = "📤"
	statusDone            = "✅"
	statusPaused          = "⏸️"
)

// Типы сообщений для обновления прогресса
type progressMsg int
type completeMsg struct{}

// Модель приложения
type model struct {
	currentFile int      // индекс текущего файла
	files       []string // список файлов для загрузки
	progress    int      // прогресс текущего файла (0-100)
	completed   bool     // завершена ли вся операция
	width       int      // ширина терминала для адаптации
}

// Инициализация: начинаем загрузку первого файла
func (m model) Init() tea.Cmd {
	return startProgress(m.currentFile)
}

// Функция, которая эмулирует прогресс: отправляет сообщения каждые 50ms
func startProgress(fileIndex int) tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg {
		return progressMsg(1) // увеличиваем прогресс на 1
	})
}

// Обработка сообщений
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Изменение размера окна (для адаптивного интерфейса)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	// Прогресс загрузки
	case progressMsg:
		// Если уже всё завершено, игнорируем
		if m.completed {
			return m, nil
		}

		// Увеличиваем прогресс текущего файла
		m.progress += int(msg)

		// Если текущий файл загружен
		if m.progress >= 100 {
			m.progress = 100

			// Переходим к следующему файлу
			if m.currentFile+1 < len(m.files) {
				m.currentFile++
				m.progress = 0
				// Запускаем загрузку следующего файла
				return m, startProgress(m.currentFile)
			} else {
				// Все файлы загружены
				m.completed = true
				// Отправляем сообщение о завершении через 1 секунду
				return m, tea.Sequence(
					tea.Tick(time.Second, func(time.Time) tea.Msg {
						return completeMsg{}
					}),
				)
			}
		}

		// Продолжаем загрузку текущего файла
		return m, startProgress(m.currentFile)

	// Завершение работы (выход через 1 секунду после завершения)
	case completeMsg:
		return m, tea.Quit
	}

	return m, nil
}

// Отрисовка интерфейса
func (m model) View() string {
	var s strings.Builder

	// Заголовок
	s.WriteString("📥 Загрузка файлов\n")
	s.WriteString(strings.Repeat("=", min(50, m.width)) + "\n\n")

	if m.completed {
		// Финальный экран
		s.WriteString("✅ Все файлы успешно загружены!\n\n")
		s.WriteString(strings.Repeat("🎉", min(20, m.width/2)) + "\n")
		s.WriteString("\nНажмите Ctrl+C для выхода\n")
	} else {
		wg := sync.WaitGroup{}
		wg.Add(len(m.files))
		// Отображаем все файлы с индикаторами
		for i, file := range m.files {
			go func(i int, file string) {
				defer wg.Done()

				status := statusWaitingForStart
				progressValue := 0

				if i < m.currentFile {
					// Уже загруженные файлы
					status = statusDone
					progressValue = 100
				} else if i == m.currentFile {
					// Текущий загружаемый файл
					status = statusInProgress
					progressValue = m.progress
				} else {
					// Ожидающие файлы
					status = statusPaused
					progressValue = 0
				}

				// Имя файла с обрезкой
				fileName := file
				maxNameLen := 30
				if len(fileName) > maxNameLen {
					fileName = fileName[:maxNameLen-3] + "..."
				}

				// Формируем строку с прогрессом
				s.WriteString(fmt.Sprintf("%s %-*s ", status, maxNameLen+2, fileName))

				// Рисуем прогресс-бар
				barLength := 30
				if m.width > 0 && m.width < barLength+50 {
					barLength = max(10, m.width-50)
				}

				filled := int(float64(progressValue) / 100 * float64(barLength))
				bar := strings.Repeat("█", filled) + strings.Repeat("░", barLength-filled)

				// Для текущего файла показываем процент, для остальных — просто статус
				if i == m.currentFile {
					s.WriteString(fmt.Sprintf("[%s] %3d%%\n", bar, progressValue))
				} else if i < m.currentFile {
					s.WriteString(fmt.Sprintf("[%s] Готово\n", bar))
				} else {
					s.WriteString(fmt.Sprintf("[%s] Ожидание\n", bar))
				}
			}(i, file)
		}

		/**
		for i, file := range m.files {

		}*/

		wg.Wait()

		// Общая статистика
		s.WriteString("\n" + strings.Repeat("─", min(50, m.width)) + "\n")
		completed := m.currentFile
		if m.progress == 100 && !m.completed {
			completed++
		}
		s.WriteString(fmt.Sprintf("📊 Прогресс: %d/%d файлов\n", completed, len(m.files)))

		// Анимация спиннера для текущей загрузки
		spinner := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		spinIndex := (m.progress / 2) % len(spinner)
		s.WriteString(fmt.Sprintf("%s Загрузка: %s (%d%%)\n",
			spinner[spinIndex],
			m.files[m.currentFile],
			m.progress))
	}

	// Подсказки
	s.WriteString("\n" + strings.Repeat("─", min(50, m.width)) + "\n")
	s.WriteString("💡 Нажмите Ctrl+C для выхода\n")

	return s.String()
}

// Вспомогательные функции
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	// Список файлов для "загрузки"
	files := []string{
		"document.pdf",
		"image_very_long_filename_that_should_be_truncated.jpg",
		"video_tutorial.mp4",
		"software_installer.exe",
		"archive_with_data.zip",
	}

	initialModel := model{
		files:       files,
		currentFile: 0,
		progress:    0,
		completed:   false,
		width:       80,
	}

	p := tea.NewProgram(initialModel)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка: %v", err)
	}
}
