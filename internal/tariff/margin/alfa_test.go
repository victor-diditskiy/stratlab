package margin

import (
	"testing"
)

func TestRecommendedPositionSize(t *testing.T) {
	tests := []struct {
		name              string
		capital           float64
		thresholdPercent  float64
		expectedLimit     int64
	}{
		// Верификация из плана: при threshold=0.5 и капитале 25000 (между 5000 и 30000)
		// previousLimit = 5000
		// currentLimit = 30000
		// thresholdValue = 5000 + (30000-5000)*0.5 = 5000 + 12500 = 17500
		// Так как 25000 > 17500 → возвращаем 30000
		{
			name:              "25000 with 50% threshold returns 30000",
			capital:           25000,
			thresholdPercent:  0.5,
			expectedLimit:     30000,
		},
		{
			name:              "17500 with 50% threshold returns 5000 (below threshold)",
			capital:           17500,
			thresholdPercent:  0.5,
			expectedLimit:     5000,
		},
		{
			name:              "17000 with 50% threshold returns 5000",
			capital:           17000,
			thresholdPercent:  0.5,
			expectedLimit:     5000,
		},
		{
			name:              "capital below 5000 returns 5000",
			capital:           3000,
			thresholdPercent:  0.5,
			expectedLimit:     5000,
		},
		{
			name:              "capital 0 returns 5000",
			capital:           0,
			thresholdPercent:  0.5,
			expectedLimit:     5000,
		},
		{
			name:              "negative capital returns 5000",
			capital:           -100,
			thresholdPercent:  0.5,
			expectedLimit:     5000,
		},
		{
			name:              "10% threshold at 5000 - should return 5000",
			capital:           5000,
			thresholdPercent:  0.1,
			expectedLimit:     5000,
		},
		// threshold = 1.0: остаёмся на предыдущем лимите (100% нужно пройти до следующего)
		{
			name:              "100% threshold stays on previous limit",
			capital:           25000,
			thresholdPercent:  1.0,
			expectedLimit:     5000,
		},
		// threshold = 0.0: сразу переходим на следующий лимит
		{
			name:              "0% threshold jumps to next limit",
			capital:           25000,
			thresholdPercent:  0.0,
			expectedLimit:     30000,
		},
		{
			name:              "40000 with 50% threshold returns 30000 (below 60000 threshold)",
			capital:           40000,
			thresholdPercent:  0.5,
			expectedLimit:     30000,
		},
		{
			name:              "at exact threshold boundary",
			capital:           17500,
			thresholdPercent:  0.5,
			expectedLimit:     5000, // 17500 < 17500 → false, так что 5000
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RecommendedPositionSize(tt.capital, tt.thresholdPercent)
			if result != tt.expectedLimit {
				t.Errorf("RecommendedPositionSize(%v, %v) = %v; want %v",
					tt.capital, tt.thresholdPercent, result, tt.expectedLimit)
			}
		})
	}
}

func TestRecommendedPositionSize_PanicOnInvalidThreshold(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for threshold > 1")
		}
	}()
	RecommendedPositionSize(10000, 1.5)
}

func TestRecommendedPositionSize_PanicOnNegativeThreshold(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for negative threshold")
		}
	}()
	RecommendedPositionSize(10000, -0.1)
}