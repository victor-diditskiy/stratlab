package priceloader

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

func TestNewTickerScreen(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)

	assert.NotNil(t, s.model)
	assert.Equal(t, 0, s.selected)
	assert.Len(t, s.options, 3)
	assert.Equal(t, "Загрузить по всем тикерам из Securities", s.options[0])
	assert.Equal(t, "Выбрать тикеры вручную", s.options[1])
	assert.Equal(t, "Рассчитать торговые даты", s.options[2])
}

func TestTickerScreen_Update_Up(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)
	s.selected = 1

	msg := tea.KeyMsg{Type: tea.KeyUp, Runes: []rune{'k'}}
	_, _ = s.Update(msg)

	assert.Equal(t, 0, s.selected)
}

func TestTickerScreen_Update_Down(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)

	msg := tea.KeyMsg{Type: tea.KeyDown, Runes: []rune{'j'}}
	_, _ = s.Update(msg)

	assert.Equal(t, 1, s.selected)
}

func TestTickerScreen_Update_Enter_AllTickers(t *testing.T) {
	m := &Model{
		AllTickers: []string{"AAPL", "GOOGL", "MSFT"},
	}
	s := NewTickerScreen(m)
	s.selected = 0

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	resultModel, _ := s.Update(msg)

	assert.Equal(t, ScreenDates, resultModel.(*Model).Screen)
	assert.Equal(t, []string{"AAPL", "GOOGL", "MSFT"}, resultModel.(*Model).SelectedTickers)
}

func TestTickerScreen_Update_Enter_ManualTickers(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)
	s.selected = 1

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	resultModel, _ := s.Update(msg)

	assert.Equal(t, ScreenManualTickers, resultModel.(*Model).Screen)
	assert.Equal(t, ScreenManualTickers, s.model.Screen)
}

func TestTickerScreen_Update_Up_Boundary(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)
	s.selected = 0

	msg := tea.KeyMsg{Type: tea.KeyUp}
	resultModel, _ := s.Update(msg)

	// Не должен уйти ниже 0
	assert.Equal(t, 0, s.selected)
	assert.Equal(t, ScreenTickers, resultModel.(*Model).Screen)
}

func TestTickerScreen_Update_Down_Boundary(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)
	s.selected = 2

	msg := tea.KeyMsg{Type: tea.KeyDown}
	_, _ = s.Update(msg)

	// Не должен уйти выше len(options)-1
	assert.Equal(t, 2, s.selected)
}

func TestTickerScreen_View(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)

	view := s.View()

	assert.Contains(t, view, "Выберите тикеры")
	assert.Contains(t, view, "Загрузить по всем тикерам из Securities")
	assert.Contains(t, view, "Выбрать тикеры вручную")
	assert.Contains(t, view, "Enter")
	assert.Contains(t, view, "B/Q")
}

func TestTickerScreen_View_SelectedItem(t *testing.T) {
	m := &Model{}
	s := NewTickerScreen(m)
	s.selected = 1

	view := s.View()

	// Выбранный элемент должен иметь маркер
	assert.Contains(t, view, "▶")
}

func TestKeys(t *testing.T) {
	// Проверяем что Keys инициализированы
	assert.NotNil(t, Keys.Enter)
	assert.NotNil(t, Keys.Up)
	assert.NotNil(t, Keys.Down)
	assert.NotNil(t, Keys.Back)
	assert.NotNil(t, Keys.Backspace)
	assert.NotNil(t, Keys.Toggle)
}

func TestKeys_Enter(t *testing.T) {
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyEnter}, Keys.Enter))
	assert.False(t, key.Matches(tea.KeyMsg{Type: tea.KeyUp}, Keys.Enter))
}

func TestKeys_Up(t *testing.T) {
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyUp, Runes: []rune{'k'}}, Keys.Up))
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyUp}, Keys.Up))
	assert.False(t, key.Matches(tea.KeyMsg{Type: tea.KeyDown}, Keys.Up))
}

func TestKeys_Down(t *testing.T) {
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyDown, Runes: []rune{'j'}}, Keys.Down))
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyDown}, Keys.Down))
}

func TestKeys_Back(t *testing.T) {
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}}, Keys.Back))
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}, Keys.Back))
}

func TestKeys_Backspace(t *testing.T) {
	assert.True(t, key.Matches(tea.KeyMsg{Type: tea.KeyBackspace}, Keys.Backspace))
}