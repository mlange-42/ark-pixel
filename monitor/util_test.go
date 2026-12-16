package monitor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFind(t *testing.T) {
	arr := []string{"A", "B", "C"}

	idx, ok := find(arr, "B")
	assert.True(t, ok)
	assert.Equal(t, 1, idx)

	idx, ok = find(arr, "D")
	assert.False(t, ok)
	assert.Equal(t, -1, idx)
}

func TestRingBuffer(t *testing.T) {
	r := newRingBuffer[int](10)

	for i := range 10 {
		r.Add(i)
		assert.Equal(t, i+1, r.Len())
	}

	for i := range 10 {
		assert.Equal(t, i, r.Get(i))
	}

	for i := range 10 {
		r.Add(i + 10)
		assert.Equal(t, 10, r.Len())
		assert.Equal(t, i+1, r.Get(0))
	}

	for i := range 10 {
		assert.Equal(t, i+10, r.Get(i))
	}
}

func TestCalcTps(t *testing.T) {
	tps := calcTps(1, true)
	assert.Equal(t, 2.0, tps)

	tps = calcTps(1, false)
	assert.Equal(t, 0.0, tps)

	tps = calcTps(100, true)
	assert.Equal(t, 120.0, tps)

	tps = calcTps(100, false)
	assert.Equal(t, 80.0, tps)

	tps = calcTps(99, true)
	assert.Equal(t, 100.0, tps)

	tps = calcTps(99, false)
	assert.Equal(t, 80.0, tps)

	tps = calcTps(12345, true)
	assert.Equal(t, 12345.0, tps)
}

func TestCalcTicksStep(t *testing.T) {
	tests := []struct {
		max      float64
		expected float64
	}{
		// Regression: these were slightly too small due to floating point error.
		{800_000, 200_000},
		{1_500_000, 500_000},
		{5_000_000, 1_000_000},
		// Step selection.
		{10, 2},
		{1000, 200},
		{100_000, 20_000},
		{10_000_000, 2_000_000},
	}

	for _, tt := range tests {
		// Exact comparison is intended, a tolerance would hide the regression.
		assert.Equal(t, tt.expected, calcTicksStep(tt.max, 8), "max = %.0f", tt.max)
	}
}
