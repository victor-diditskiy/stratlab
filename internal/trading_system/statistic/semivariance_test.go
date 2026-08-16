package statistic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSemivarianceWorseThanAvg_EmptyInput(t *testing.T) {
	assert.InDelta(t, 0, SemivarianceWorseThanAvg(nil, 0), 0.001)
	assert.InDelta(t, 0, SemivarianceWorseThanAvg([]float64{}, 0), 0.001)
}

func TestSemivarianceWorseThanAvg_AllAboveAvg(t *testing.T) {
	result := SemivarianceWorseThanAvg([]float64{2, 4, 6}, 1)
	assert.InDelta(t, 0, result, 0.001)
}

func TestSemivarianceWorseThanAvg_AllBelowAvg(t *testing.T) {
	result := SemivarianceWorseThanAvg([]float64{1, 2, 3}, 5)
	assert.InDelta(t, 9.6667, result, 0.001)
}

func TestSemivarianceWorseThanAvg_MixedCase(t *testing.T) {
	result := SemivarianceWorseThanAvg([]float64{1, 2, 7, 10}, 5)
	assert.InDelta(t, 6.25, result, 0.001)
}

func TestSemideviationWorseThanAvg_Sqrt(t *testing.T) {
	result := SemideviationWorseThanAvg([]float64{1, 2, 7, 10}, 5)
	assert.InDelta(t, 2.5, result, 0.001)
}

func TestSemideviationWorseThanAvg_EmptyInput(t *testing.T) {
	assert.InDelta(t, 0, SemideviationWorseThanAvg(nil, 0), 0.001)
}

func TestDownsideSemivariance_EmptyInput(t *testing.T) {
	assert.InDelta(t, 0, DownsideSemivariance(nil), 0.001)
	assert.InDelta(t, 0, DownsideSemivariance([]float64{}), 0.001)
}

func TestDownsideSemivariance_AllPositive(t *testing.T) {
	result := DownsideSemivariance([]float64{1, 2, 3})
	assert.InDelta(t, 0, result, 0.001)
}

func TestDownsideSemivariance_MixedCase(t *testing.T) {
	result := DownsideSemivariance([]float64{-4, -2, 1, 3})
	assert.InDelta(t, 0.5, result, 0.001)
}

func TestDownsideSemivariance_AllNegative(t *testing.T) {
	result := DownsideSemivariance([]float64{-5, -1})
	assert.InDelta(t, 4, result, 0.001)
}

func TestDownsideSemideviation_Sqrt(t *testing.T) {
	result := DownsideSemideviation([]float64{-4, -2, 1, 3})
	assert.InDelta(t, 0.7071, result, 0.001)
}

func TestUpsideSemivariance_EmptyInput(t *testing.T) {
	assert.InDelta(t, 0, UpsideSemivariance(nil), 0.001)
	assert.InDelta(t, 0, UpsideSemivariance([]float64{}), 0.001)
}

func TestUpsideSemivariance_AllNegative(t *testing.T) {
	result := UpsideSemivariance([]float64{-1, -2, -3})
	assert.InDelta(t, 0, result, 0.001)
}

func TestUpsideSemivariance_MixedCase(t *testing.T) {
	result := UpsideSemivariance([]float64{-3, 1, 5})
	assert.InDelta(t, 2.6667, result, 0.001)
}

func TestUpsideSemideviation_Sqrt(t *testing.T) {
	result := UpsideSemideviation([]float64{-3, 1, 5})
	assert.InDelta(t, 1.6330, result, 0.001)
}

func TestDeviationStability_BothPositive(t *testing.T) {
	result := DeviationStability(2.0, 1.0)
	assert.InDelta(t, 2.0, result, 0.001)
}

func TestDeviationStability_DownsideZero(t *testing.T) {
	result := DeviationStability(2.0, 0.0)
	assert.InDelta(t, 0, result, 0.001)
}

func TestDeviationStability_UpsideZero(t *testing.T) {
	result := DeviationStability(0.0, 2.0)
	assert.InDelta(t, 0, result, 0.001)
}

func TestDeviationStability_BothZero(t *testing.T) {
	result := DeviationStability(0.0, 0.0)
	assert.InDelta(t, 0, result, 0.001)
}
