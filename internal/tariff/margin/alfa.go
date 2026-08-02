package margin

// TariffLevel представляет уровень тарифа для маржинальной комиссии Alfa
type TariffLevel struct {
	Limit            int64   // Лимит (порог для перехода на следующий уровень)
	DailyCost        float64 // Дневная стоимость в рублях
	DailyCostPercent float64 // Дневная стоимость в процентах (для процентных тарифов)
}

// alfaTariffs содержит все уровни тарифов Alfa для маржинальных позиций
var alfaTariffs = []TariffLevel{
	{Limit: 5000, DailyCost: 0, DailyCostPercent: 0},            // 0-5000: бесплатно
	{Limit: 30000, DailyCost: 30, DailyCostPercent: 0},          // 5000-30000: 30 ₽/день
	{Limit: 90000, DailyCost: 90, DailyCostPercent: 0},          // 30000-90000: 90 ₽/день
	{Limit: 200000, DailyCost: 190, DailyCostPercent: 0},        // 90000-200000: 190 ₽/день
	{Limit: 650000, DailyCost: 590, DailyCostPercent: 0},        // 200000-650000: 590 ₽/день
	{Limit: 1500000, DailyCost: 1360, DailyCostPercent: 0},      // 650000-1500000: 1360 ₽/день
	{Limit: 3000000, DailyCost: 2690, DailyCostPercent: 0},      // 1500000-3000000: 2690 ₽/день
	{Limit: 6000000, DailyCost: 5290, DailyCostPercent: 0},      // 3000000-6000000: 5290 ₽/день
	{Limit: 9000000, DailyCost: 7690, DailyCostPercent: 0},      // 6000000-9000000: 7690 ₽/день
	{Limit: 35000000, DailyCost: 0, DailyCostPercent: 0.00084},  // 9000000-35000000: 0.084%/день
	{Limit: 100000000, DailyCost: 0, DailyCostPercent: 0.00078}, // 35000000-100000000: 0.078%/день
	{Limit: 0, DailyCost: 0, DailyCostPercent: 0.00068},         // 100000000+: 0.068%/день (последний уровень, limit = 0)
}

// FindTariffLevel находит соответствующий уровень тарифа по сумме позиции
func FindTariffLevel(positionValue float64) TariffLevel {
	value := int64(positionValue)

	for _, tariff := range alfaTariffs {
		if tariff.Limit == 0 || value < tariff.Limit {
			return tariff
		}
	}

	// Fallback на последний уровень (должен быть достигнут если value >= 100000000)
	return alfaTariffs[len(alfaTariffs)-1]
}

// CalculateAlfaMarginCommission рассчитывает маржинальную комиссию по тарифам Alfa
// positionValue - стоимость позиции в рублях
// days - количество дней удержания позиции
// Возвращает суммарную комиссию за весь период
func CalculateAlfaMarginCommission(positionValue float64, days int) float64 {
	if positionValue <= 0 || days <= 0 {
		return 0
	}

	tariff := FindTariffLevel(positionValue)

	// Если это процентный тариф (для крупных позиций)
	if tariff.DailyCostPercent > 0 {
		dailyCommission := positionValue * tariff.DailyCostPercent
		return dailyCommission * float64(days)
	}

	// Если это фиксированный тариф в рублях
	return tariff.DailyCost * float64(days)
}

// RecommendedPositionSize возвращает рекомендуемый размер позиции на основе тарифов Alfa
// capital - текущий капитал
// thresholdPercent - порог перехода между тарифами (0.5 = 50%, 0.1 = 10%)
// thresholdPercent должен быть в диапазоне [0, 1]
func RecommendedPositionSize(capital float64, thresholdPercent float64) int64 {
	if capital <= 0 {
		return alfaTariffs[0].Limit - 1
	}

	if thresholdPercent < 0 || thresholdPercent > 1 {
		panic("thresholdPercent must be in range [0, 1]")
	}

	// Находим предыдущий и текущий лимиты
	var previousLimit int64
	var currentLimit int64

	for i, tariff := range alfaTariffs {
		if tariff.Limit == 0 {
			// Последний уровень (без ограничения)
			if i > 0 {
				previousLimit = alfaTariffs[i-1].Limit - 1
			}
			currentLimit = int64(capital) // Для последнего уровня возвращаем сам капитал
			break
		}
		if int64(capital) < tariff.Limit {
			// Нашли текущий тариф
			if i == 0 {
				// Первый уровень (0-5000)
				currentLimit = tariff.Limit - 1
			} else {
				previousLimit = alfaTariffs[i-1].Limit - 1
				currentLimit = tariff.Limit - 1
			}
			break
		}
		// Капитал больше текущего лимита, продолжаем
	}

	// Если мы на первом тарифе (или ниже), возвращаем текущий лимит
	if previousLimit == 0 {
		if currentLimit == 0 {
			return int64(capital)
		}
		return currentLimit - 1
	}

	// Вычисляем порог перехода
	thresholdValue := float64(previousLimit) + (float64(currentLimit)-float64(previousLimit))*thresholdPercent

	// Если капитал <= порога - возвращаем предыдущий лимит, иначе - текущий
	if capital <= thresholdValue {
		return previousLimit
	}
	if currentLimit == 0 {
		return int64(capital)
	}
	return currentLimit
}
