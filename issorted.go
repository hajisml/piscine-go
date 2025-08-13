package piscine

func SortCheck(a, b int) int {
	if a > b {
		return 1
	}
	if a == b {
		return 0
	}
	return -1
}

func IsSorted(f func(a, b int) int, a []int) bool {
	for i, value := range a[:len(a)-1] {
		if f(value, a[i+1]) == 0 {
			continue
		}
		if f(value, a[i+1]) == 1 {
			for j, value := range a[:len(a)-1] {
				if f(value, a[j+1]) == -1 {
					return false
				}
			}
			return true
		}
		if f(value, a[i+1]) == -1 {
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
