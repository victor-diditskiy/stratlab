package statistic

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStdDev_Empty(t *testing.T) {
	assert.InDelta(t, 0, StdDev(nil), 0.001)
	assert.InDelta(t, 0, StdDev([]float64{}), 0.001)
}

func TestStdDev_SingleValue(t *testing.T) {
	assert.InDelta(t, 0, StdDev([]float64{5.0}), 0.001)
}

func TestStdDev_TwoValues(t *testing.T) {
	std := StdDev([]float64{1.0, 3.0})
	expected := math.Sqrt(2.0)
	assert.InDelta(t, expected, std, 0.001)
}

func TestStdDev_IdenticalValues(t *testing.T) {
	assert.InDelta(t, 0, StdDev([]float64{10.0, 10.0, 10.0}), 0.001)
}

func TestStdDev_NegativeValues(t *testing.T) {
	std := StdDev([]float64{-2.0, 0.0, 2.0})
	assert.InDelta(t, 2.0, std, 0.001)
}

func TestStdDev_SampleVariance(t *testing.T) {
	std := StdDev([]float64{1.0, 2.0, 3.0})
	assert.InDelta(t, 1.0, std, 0.001)
}

func TestMean_Empty(t *testing.T) {
	assert.InDelta(t, 0, Mean(nil), 0.001)
	assert.InDelta(t, 0, Mean([]float64{}), 0.001)
}

func TestMean_SingleValue(t *testing.T) {
	assert.InDelta(t, 42.0, Mean([]float64{42.0}), 0.001)
}

func TestMean_MultipleValues(t *testing.T) {
	mean := Mean([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	assert.InDelta(t, 3.0, mean, 0.001)
}

func TestMean_NegativeValues(t *testing.T) {
	mean := Mean([]float64{-10.0, 0.0, 10.0})
	assert.InDelta(t, 0.0, mean, 0.001)
}

func TestMean_AllNegative(t *testing.T) {
	mean := Mean([]float64{-5.0, -15.0})
	assert.InDelta(t, -10.0, mean, 0.001)
}

func TestStdNegativeDev_Empty(t *testing.T) {
	assert.InDelta(t, 0, StdNegativeDev(nil), 0.001)
	assert.InDelta(t, 0, StdNegativeDev([]float64{}), 0.001)
}

func TestStdNegativeDev_NoNegativeValues(t *testing.T) {
	assert.InDelta(t, 0, StdNegativeDev([]float64{1.0, 2.0, 3.0}), 0.001)
}

func TestStdNegativeDev_SingleNegative(t *testing.T) {
	assert.InDelta(t, 0, StdNegativeDev([]float64{1.0, -1.0}), 0.001)
}

func TestStdNegativeDev_MultipleNegatives(t *testing.T) {
	std := StdNegativeDev([]float64{1.0, -1.0, -2.0, -3.0, 2.0})
	assert.InDelta(t, 1.0, std, 0.001)
}

func TestStdNegativeDev_AllNegative(t *testing.T) {
	std := StdNegativeDev([]float64{-2.0, -6.0})
	expected := math.Sqrt(8.0)
	assert.InDelta(t, expected, std, 0.001)
}

func TestStdNegativeDev_MixedWithZero(t *testing.T) {
	std := StdNegativeDev([]float64{0.0, -1.0, -2.0, 3.0, -3.0})
	assert.InDelta(t, 1.0, std, 0.001)
}
