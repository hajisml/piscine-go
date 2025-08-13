package piscine

func Abort(a, b, c, d, e int) int {
	sorted := []int{a, b, c, d, e}

	for range sorted {
		for i, v := range sorted {
			if i != len(sorted)-1 && v > sorted[i+1] {
				sorted[i], sorted[i+1] = sorted[i+1], sorted[i]
			}
		}
	}

	return sorted[2]
}
