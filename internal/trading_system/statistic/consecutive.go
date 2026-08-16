package statistic

import (
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// MaxConsecutive возвращает максимальное количество подряд идущих выигрышей (wins=true) или убытков (wins=false)
// Сделка с Profit == 0 не считается ни выигрышем, ни убытком — счётчик сбрасывается.
func MaxConsecutive(dealList []*deals.Deal, wins bool) int {
	if len(dealList) == 0 {
		return 0
	}

	maxCount := 0
	currentCount := 0

	for _, d := range dealList {
		if wins && d.Profit > 0 {
			currentCount++
		} else if !wins && d.Profit < 0 {
			currentCount++
		} else {
			if currentCount > maxCount {
				maxCount = currentCount
			}
			currentCount = 0
		}
	}

	if currentCount > maxCount {
		maxCount = currentCount
	}

	return maxCount
}
