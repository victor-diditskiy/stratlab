package momentum

// Периоды SMA для расчёта momentum
var SMAPeriods = []int{5, 10, 20, 50, 100, 200}

// MomentumPairs определяет пары периодов для расчёта momentum: short/long
var MomentumPairs = [][2]int{
	{5, 50},
	{10, 100},
	{20, 200},
}