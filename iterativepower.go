package piscine

func IterativePower(nb int, power int) int {
	if nb <= 0 || power <= 0 {
		return 0
	}
	powered := nb * nb

	for i := power; i > 0; i-- {
		powered += nb * nb
	}

	if powered < nb {
		return 0
	}
	return powered
}
