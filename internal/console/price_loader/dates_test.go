package priceloader

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

func TestNewDatesScreen(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)

	assert.NotNil(t, s.model)
	assert.Equal(t, 0, s.selected)
	assert.Len(t, s.options, 5)
	assert.Equal(t, "С последней загрузки", s.options[0])
	assert.Equal(t, "За текущий год", s.options[1])
	assert.Equal(t, "За 2 года", s.options[2])
	assert.Equal(t, "За 5 лет", s.options[3])
	assert.Equal(t, "Ручной диапазон", s.options[4])
}

func TestDatesScreen_Update_Up(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)
	s.selected = 1

	msg := tea.KeyMsg{Type: tea.KeyUp}
	_, _ = s.Update(msg)

	assert.Equal(t, 0, s.selected)
}

func TestDatesScreen_Update_Down(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)

	msg := tea.KeyMsg{Type: tea.KeyDown}
	_, _ = s.Update(msg)

	assert.Equal(t, 1, s.selected)
}

func TestDatesScreen_Update_Enter_Default(t *testing.T) {
	m := &Model{
		SelectedTickers: []string{"AAPL"},
		Loader:          nil, // Без loader переходит на Result
	}
	s := NewDatesScreen(m)
	s.selected = 0

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	resultModel, _ := s.Update(msg)

	// Без loader переходит на Result (защита от nil pointer)
	assert.Equal(t, ScreenResult, resultModel.(*Model).Screen)
}

func TestDatesScreen_Update_Enter_Manual(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)
	s.selected = 4 // Ручной диапазон

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	resultModel, _ := s.Update(msg)

	assert.Equal(t, ScreenManualDates, resultModel.(*Model).Screen)
}

func TestDatesScreen_Update_Back(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}}
	resultModel, _ := s.Update(msg)

	assert.Equal(t, ScreenTickers, resultModel.(*Model).Screen)
	assert.Equal(t, ScreenTickers, s.model.Screen)
}

func TestDatesScreen_Update_Up_Boundary(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)
	s.selected = 0

	msg := tea.KeyMsg{Type: tea.KeyUp}
	s.Update(msg)

	assert.Equal(t, 0, s.selected)
}

func TestDatesScreen_Update_Down_Boundary(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)
	s.selected = 4 // Ручной диапазон - последняя опция

	msg := tea.KeyMsg{Type: tea.KeyDown}
	s.Update(msg)

	assert.Equal(t, 4, s.selected)
}

func TestDatesScreen_View(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)

	view := s.View()

	assert.Contains(t, view, "Выберите диапазон дат")
	assert.Contains(t, view, "С последней загрузки")
	assert.Contains(t, view, "За текущий год")
	assert.Contains(t, view, "За 2 года")
	assert.Contains(t, view, "За 5 лет")
	assert.Contains(t, view, "Ручной диапазон")
	assert.Contains(t, view, "Enter")
	assert.Contains(t, view, "B/Q")
}

func TestDatesScreen_View_WithLastLoadDate(t *testing.T) {
	m := &Model{}
	lastDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	m.LastLoadDate = &lastDate
	s := NewDatesScreen(m)

	view := s.View()

	assert.Contains(t, view, "Последняя загрузка: 2024-01-15")
}

func TestDatesScreen_View_SelectedItem(t *testing.T) {
	m := &Model{}
	s := NewDatesScreen(m)
	s.selected = 1

	view := s.View()

	assert.Contains(t, view, "▶")
}

// ManualDatesScreen тесты

func TestNewManualDatesScreen(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	assert.NotNil(t, s.model)
	assert.Equal(t, 0, s.step)
	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_DigitInput(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	msg := tea.KeyMsg{Runes: []rune{'2'}}
	_, _ = s.Update(msg)

	assert.Equal(t, "2", s.input)
}

func TestManualDatesScreen_Update_MultipleDigits(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	s.Update(tea.KeyMsg{Runes: []rune{'2'}})
	s.Update(tea.KeyMsg{Runes: []rune{'0'}})
	s.Update(tea.KeyMsg{Runes: []rune{'2'}})
	s.Update(tea.KeyMsg{Runes: []rune{'4'}})
	s.Update(tea.KeyMsg{Runes: []rune{'-'}})
	s.Update(tea.KeyMsg{Runes: []rune{'0'}})
	s.Update(tea.KeyMsg{Runes: []rune{'1'}})
	s.Update(tea.KeyMsg{Runes: []rune{'-'}})
	s.Update(tea.KeyMsg{Runes: []rune{'0'}})
	s.Update(tea.KeyMsg{Runes: []rune{'1'}})

	assert.Equal(t, "2024-01-01", s.input)
}

func TestManualDatesScreen_Update_NonDigitIgnored(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	s.Update(tea.KeyMsg{Runes: []rune{'a'}})
	s.Update(tea.KeyMsg{Runes: []rune{'b'}})
	s.Update(tea.KeyMsg{Runes: []rune{'c'}})

	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_Backspace(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.input = "2024"

	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	s.Update(msg)

	assert.Equal(t, "202", s.input)
}

func TestManualDatesScreen_Update_Backspace_Empty(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	s.Update(msg)

	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_Back(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.input = "2024"
	s.step = 1

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}}
	resultModel, _ := s.Update(msg)

	assert.Equal(t, ScreenDates, resultModel.(*Model).Screen)
	assert.Equal(t, 0, s.step)
	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_Enter_Step0(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.input = "2024-01-01"

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	s.Update(msg)

	assert.Equal(t, 1, s.step)
	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_Enter_Step1(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.step = 1
	s.input = "2024-12-31"

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	s.Update(msg)

	assert.Equal(t, 2, s.step)
	assert.Empty(t, s.input)
}

func TestManualDatesScreen_Update_Enter_Step2(t *testing.T) {
	m := &Model{
		SelectedTickers: []string{"AAPL"},
		Loader:          nil,
	}
	s := NewManualDatesScreen(m)
	s.step = 2
	s.fromDate = "2026-04-15"
	s.toDate = "2026-04-17"

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	resultModel, _ := s.Update(msg)

	// Переходит на ConfirmScreen
	assert.Equal(t, ScreenPriceLoadingConfirm, resultModel.(*Model).Screen)
}

func TestManualDatesScreen_View_Step0(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)

	view := s.View()

	assert.Contains(t, view, "Дата ОТ")
	assert.Contains(t, view, "YYYY-MM-DD")
}

func TestManualDatesScreen_View_Step1(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.step = 1
	s.input = "2024"

	view := s.View()

	assert.Contains(t, view, "Дата ДО")
	assert.Contains(t, view, "202")
}

func TestManualDatesScreen_View_Step2(t *testing.T) {
	m := &Model{}
	s := NewManualDatesScreen(m)
	s.step = 2

	view := s.View()

	assert.Contains(t, view, "Подтвердите")
}