package piscine

func FindNextPrime(nb int) int {
	if nb < 0 {
		return 2
	}
	for i := 0; i < 1000000; i++ {
		if IsPrime(nb) {
			return nb
		}
		nb++
	}
	return 0
}
