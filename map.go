package piscine

func Map(f func(int) bool, a []int) []bool {
	mapped := []bool{}

	for _, value := range a {
		mapped = append(mapped, f(value))
	}

	return mapped
}
