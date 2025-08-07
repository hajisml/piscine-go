package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return []int(nil)
	}

	cake := make([]int, max-min)

	for i := range cake {
		cake[i] = min + i
	}

	return cake
}
