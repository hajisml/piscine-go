package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for i, val := range a[:len(a)-1] {
		if f(value, a[i+1]) == 0 {
			continue
		}
		if f(val, a[i+1]) == 1 {
			for j, value := range a[:len(a)-1] {
				if f(value, a[j+1]) == -1 {
					return false
				}
			}
			return true
		}
		if f(val, a[i+1]) == -1 {
			for j, value := range a[:len(a)-1] {
				if f(value, a[j+1]) == 1 {
					return false
				}
			}
			return true
		}
	}

	return true
}
