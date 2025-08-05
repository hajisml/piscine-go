package piscine

func Compare(a, b string) int {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	runesA := []rune(a)
	runesB := []rune(b)

	switch {
	case a == b:
		return 0
	case a != b && runesA[0] != runesB[0]:
		return -1
	default:
		return 1
	}
}
