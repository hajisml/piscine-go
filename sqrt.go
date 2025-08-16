package piscine

func Sqrt(nb int) int {
	sqrt := float64(nb)
	nbFloat := float64(nb)

	// newton's iterative method
	// more iterations increase accuracy

	for range 10 {
		// z = z - (z*z - nbz) / (2 * z)
		sqrt -= (sqrt*sqrt - nbFloat) / (2 * sqrt)
	}
	if int(sqrt)*int(sqrt) == nb {
		return int(sqrt)
	}
	return 0
}
