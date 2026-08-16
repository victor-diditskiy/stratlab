package future_rtc

func underThresholds(koef float64, longThreshold float64, shortThreshold float64) bool {
	if koef <= shortThreshold {
		return true
	} else if koef >= longThreshold {
		return true
	}

	return false
}
