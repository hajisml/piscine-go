package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return []int(nil)
	}

	cake := make([]int, max-min)

	for i := 0; i < len(cake); i++ {
		cake[i] = min + i
	}

	return cake
}
