package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}

	if nb == 0 || nb == 1 {
		return 1
	}

	factorial := 1

	for i := nb; i > 0; i-- {
		factorial *= i
		if factorial < nb { // handle the integer overflow because the count restarts
			return 0
		}
	}

	return factorial
}
