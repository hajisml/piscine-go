package piscine

func IterativePower(nb int, power int) int {
	if power <= 0 {
		return 0
	}
	powered := 1

	for i := power; i > 0; i-- {
		powered *= nb
	}

	if powered < nb {
		return 0
	}
	return powered
}
