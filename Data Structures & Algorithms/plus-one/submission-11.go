func plusOne(digits []int) []int {
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] != 9 {
			digits[i]++ // plus one
			return digits
		}
		digits[i] = 0
	}
	// if till this time, all els in the array must be all zero.
	return append([]int{1}, digits...)
}
