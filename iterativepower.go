package piscine

func IterativePower(nb int, power int) int {
	powered := nb * nb

	for range power {
		powered += nb * nb
	}

	if powered < nb {
		return 0
	}
	return powered
}
