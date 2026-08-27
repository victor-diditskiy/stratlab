package indicators

import "github.com/victor-diditskiy/finam-downloader/internal/store"

// CalculateSMA вычисляет простое скользящее среднее для period баров назад от currentIdx (не включая currentIdx)
// Если i-period < 0, то берём от 0 до i (не включая i)
func CalculateSMA(prices []*store.PriceCandle, currentIdx, period int) *float64 {
	if currentIdx <= 0 || len(prices) == 0 {
		return nil
	}

	// Определяем startIdx: i-period (не включая i)
	startIdx := currentIdx - period
	if startIdx < 0 {
		startIdx = 0
	}
	available := currentIdx - startIdx
	if available <= 0 {
		return nil
	}

	var sum float64
	for i := startIdx; i < currentIdx; i++ {
		sum += prices[i].Close
	}
	sma := sum / float64(available)
	return &sma
}
