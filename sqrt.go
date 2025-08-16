package piscine

func Sqrt(nb int) int {
	sqrt := float64(nb)
	nbFloat := float64(nb)

	if nb == 0 {
		return 0
	}

	// newton's iterative method
	// more iterations increase accuracy

	for i := 0; i < 10; i++ {
		// z = z - (z*z - nbz) / (2 * z)
		sqrt -= (sqrt*sqrt - nbFloat) / (2 * sqrt)
	}
	if int(sqrt)*int(sqrt) == nb {
		return int(sqrt)
	}
	return 0
}
