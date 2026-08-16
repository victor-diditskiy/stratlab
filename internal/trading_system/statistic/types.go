package statistic

import (
	"time"
)

// CapitalPoint представляет значение капитала на конкретную дату
type CapitalPoint struct {
	Date    time.Time
	Capital float64
}

// MaxDrawdownPeriodInfo содержит информацию о максимальном периоде просадки
type MaxDrawdownPeriodInfo struct {
	StartDate    time.Time // Дата достижения пика
	EndDate      time.Time // Дата восстановления до пика
	DurationDays int       // Продолжительность в днях
	PeakValue    float64   // Значение пика
	TroughValue  float64   // Минимальное значение в период просадки
}
