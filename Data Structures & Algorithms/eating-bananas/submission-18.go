import "slices"

func minEatingSpeed(piles []int, h int) int {
	l, r := 1, slices.Max(piles)
	for l < r {
		// number of bananasa you eat per 1 hour
		mid := l + (r-l) / 2
		// total hour
		hours := 0
		for _, p := range piles {
			k := p / mid
			if p % mid != 0 {
				k++
			}
			hours += k
		} 
		if hours <= h {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}
