package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return []int{}
	}

	cake := []int{}

	for i := min; i < max; i++ {
		cake = append(cake, i)
	}

	return cake
}
