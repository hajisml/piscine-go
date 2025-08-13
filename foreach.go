package piscine

func ForEach(f func(int), a []int) {
	if len(a) == 0 {
		return
	}

	for _, item := range a {
		f(item)
	}
}
