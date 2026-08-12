package functions

import "time"

// CalculateDuration returns the minimum, maximum, and arithmetic mean of a
// duration sample. It returns zero values when durations is empty.
func CalculateDuration(durations []time.Duration) (min, max, mean time.Duration) {
	if len(durations) == 0 {
		return 0, 0, 0
	}

	min = durations[0]
	max = durations[0]

	var total time.Duration

	for _, d := range durations {
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
		total += d
	}

	mean = total / time.Duration(len(durations))
	return
}
