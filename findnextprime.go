package piscine

func FindNextPrime(nb int) int {
	if nb < 0 {
		return 2
	}
	for !IsPrime(nb) {
		nb++
	}
	return nb
}
