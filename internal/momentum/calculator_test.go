package momentum

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestGroupSMAByDate проверяет группировку SMA данных по датам.
// Входящие данные: слайс структур Sma с разными датами и периодами.
// Ожидаемый результат: map[date] → map[period] → value с правильной группировкой.
func TestGroupSMAByDate(t *testing.T) {
	smaData := []store.Sma{
		{TickerID: "AAPL", Period: 5, Value: 100.0, Date: "2024-01-01"},
		{TickerID: "AAPL", Period: 10, Value: 105.0, Date: "2024-01-01"},
		{TickerID: "AAPL", Period: 50, Value: 110.0, Date: "2024-01-01"},
		{TickerID: "AAPL", Period: 5, Value: 101.0, Date: "2024-01-02"},
		{TickerID: "AAPL", Period: 50, Value: 111.0, Date: "2024-01-02"},
	}

	result := groupSMAByDate(smaData)

	assert.Len(t, result, 2)
	assert.Len(t, result["2024-01-01"], 3)
	assert.Len(t, result["2024-01-02"], 2)
}

// TestCalculateMomentumForDates_HappyPath проверяет успешный расчёт momentum для всех трёх пар периодов (5/50, 10/100, 20/200).
// AC-HAPPY.1, AC-HAPPY.5: когда есть SMA для всех нужных периодов, должны рассчитаться все три momentum.
func TestCalculateMomentumForDates_HappyPath(t *testing.T) {
	// AC-HAPPY.1, AC-HAPPY.5: успешный расчёт для всех трёх пар
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:   100.0,
			10:  200.0,
			20:  300.0,
			50:  1000.0,
			100: 2000.0,
			200: 3000.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// Ожидаем 3 momentum: 5/50, 10/100, 20/200
	assert.Len(t, result, 3)

	// Проверяем значения
	momentumMap := make(map[string]float64)
	for _, m := range result {
		momentumMap[string(m.Ratio)] = m.Value
	}

	// 5/50 = (100-1000)/1000*100 = -90
	assert.InDelta(t, -90.0, momentumMap["5/50"], 0.001)
	// 10/100 = (200-2000)/2000*100 = -90
	assert.InDelta(t, -90.0, momentumMap["10/100"], 0.001)
	// 20/200 = (300-3000)/3000*100 = -90
	assert.InDelta(t, -90.0, momentumMap["20/200"], 0.001)
}

// TestCalculateMomentumForDates_PartialData проверяет расчёт momentum при частичном наборе SMA.
// AC-EDGE.2: когда есть только периоды 5 и 50, должен рассчитаться только momentum 5/50.
func TestCalculateMomentumForDates_PartialData(t *testing.T) {
	// AC-EDGE.2: тикер с частичным набором SMA (только 5 и 50)
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:  100.0,
			50: 1000.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// Ожидаем только 1 momentum: 5/50
	assert.Len(t, result, 1)
	assert.Equal(t, store.MomentumRatio5_50, result[0].Ratio)
	assert.InDelta(t, -90.0, result[0].Value, 0.001)
}

// TestCalculateMomentumForDates_OnlyShortPeriod проверяет поведение когда есть только короткие периоды SMA.
// AC-EDGE.1: когда есть только SMA коротких периодов (5, 10, 20), без длинных (50, 100, 200), momentum не рассчитывается.
func TestCalculateMomentumForDates_OnlyShortPeriod(t *testing.T) {
	// AC-EDGE.1: есть только короткий период, нет длинного
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:  100.0,
			10: 200.0,
			20: 300.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// Не должно быть momentum — нет длинных периодов
	assert.Len(t, result, 0)
}

// TestCalculateMomentumForDates_DivisionByZero проверяет защиту от деления на ноль.
// Edge case: когда long period = 0, momentum не должен рассчитываться (деление на ноль не происходит).
func TestCalculateMomentumForDates_DivisionByZero(t *testing.T) {
	// Edge case: long period = 0
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:  100.0,
			50: 0.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// Не должно быть momentum — деление на ноль
	assert.Len(t, result, 0)
}

// TestCalculateMomentumForDates_MissingShortPeriod проверяет поведение когда есть только длинные периоды.
// Edge case: когда есть только SMA длинных периодов (50, 100), без коротких (5, 10), momentum не рассчитывается.
func TestCalculateMomentumForDates_MissingShortPeriod(t *testing.T) {
	// Edge case: есть long период, но нет short
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			50:  1000.0,
			100: 2000.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// Не должно быть momentum — нет short периодов
	assert.Len(t, result, 0)
}

// TestCalculateMomentumForDates_EmptyInput проверяет поведение при пустых входных данных.
// Edge case: когда передана пустая мапа (нет данных SMA), результат должен быть пустым.
func TestCalculateMomentumForDates_EmptyInput(t *testing.T) {
	smaByDate := map[string]map[int]float64{}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	assert.Len(t, result, 0)
}

// TestCalculateMomentumForDates_AllPairsCalculated проверяет расчёт momentum для нескольких дат.
// Happy path: когда есть SMA для всех периодов на нескольких датах, для каждой даты должны рассчитаться все три пары.
func TestCalculateMomentumForDates_AllPairsCalculated(t *testing.T) {
	// Проверяем что все три пары рассчитываются когда есть все данные
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:   150.0,
			10:  250.0,
			20:  350.0,
			50:  1000.0,
			100: 2500.0,
			200: 5000.0,
		},
		"2024-01-02": {
			5:   160.0,
			10:  260.0,
			20:  360.0,
			50:  1100.0,
			100: 2600.0,
			200: 5100.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	// 2 даты × 3 пары = 6 momentum
	assert.Len(t, result, 6)

	// Проверяем конкретные значения для каждой даты и пары
	// 2024-01-01: (150-1000)/1000*100=-85, (250-2500)/2500*100=-90, (350-5000)/5000*100=-93
	// 2024-01-02: (160-1100)/1100*100≈-85.45, (260-2600)/2600*100=-90, (360-5100)/5100*100≈-92.94
	expectedValues := map[string]float64{
		"2024-01-01|5/50":   (150.0 - 1000.0) / 1000.0 * 100,
		"2024-01-01|10/100": (250.0 - 2500.0) / 2500.0 * 100,
		"2024-01-01|20/200": (350.0 - 5000.0) / 5000.0 * 100,
		"2024-01-02|5/50":   (160.0 - 1100.0) / 1100.0 * 100,
		"2024-01-02|10/100": (260.0 - 2600.0) / 2600.0 * 100,
		"2024-01-02|20/200": (360.0 - 5100.0) / 5100.0 * 100,
	}

	for _, m := range result {
		key := m.Date + "|" + string(m.Ratio)
		expected, ok := expectedValues[key]
		assert.True(t, ok, "unexpected momentum: %s", key)
		assert.InDelta(t, expected, m.Value, 0.001, "value mismatch for %s", key)
	}
}

// TestCalculateMomentumForDates_DateParsing проверяет корректность обработки даты.
// Edge case: дата должна сохраняться как строка без изменений.
func TestCalculateMomentumForDates_DateParsing(t *testing.T) {
	smaByDate := map[string]map[int]float64{
		"2024-12-31": {
			5:  100.0,
			50: 1000.0,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	assert.Len(t, result, 1)
	// Проверяем что дата корректно парсится
	assert.Equal(t, "2024-12-31", result[0].Date)
}

// TestCalculateMomentumForDates_ValuesPrecision проверяет точность вычислений momentum.
// Проверяется что результат деления short/long периодов вычисляется корректно.
func TestCalculateMomentumForDates_ValuesPrecision(t *testing.T) {
	smaByDate := map[string]map[int]float64{
		"2024-01-01": {
			5:  123.456,
			50: 987.654,
		},
	}

	result, err := calculateMomentumForDates("AAPL", smaByDate)
	assert.NoError(t, err)

	assert.Len(t, result, 1)
	// (123.456 - 987.654) / 987.654 * 100 ≈ -87.5
	expected := (123.456 - 987.654) / 987.654 * 100
	assert.InDelta(t, expected, result[0].Value, 0.0001)
}