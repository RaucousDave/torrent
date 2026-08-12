package functions

import (
	"sort"
	"time"
)

// CalculatePercentile returns the requested percentile from durations. The
// input slice is sorted in place, and an empty slice produces zero.
func CalculatePercentile(durations []time.Duration, percentile float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	index := int(float64(len(durations)) * percentile / 100)

	if index >= len(durations) {
		index = len(durations) - 1
	}

	return durations[index]
}
