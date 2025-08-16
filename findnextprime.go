package piscine

func FindNextPrime(nb int) int {
	if nb < 0 {
		return 0
	}
	for !IsPrime(nb) {
		nb++
	}
	return nb
}
