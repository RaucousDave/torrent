package functions

// CalculateIntStats returns the minimum, maximum, and arithmetic mean of nums.
// It returns zero values when nums is empty.
func CalculateIntStats(nums []int) (min, max, mean int) {
	if len(nums) == 0 {
		return 0, 0, 0
	}

	min = nums[0]
	max = nums[0]
	var total int
	for _, d := range nums {
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}

		total += d
	}

	return
}
