package piscine

func IterativePower(nb int, power int) int {
	powered := nb * nb

	for i := power; i > 0; i-- {
		powered += nb * nb
	}

	if powered < nb {
		return 0
	}
	return powered
}
