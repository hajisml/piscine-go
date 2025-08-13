package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 { // avoid string allocation
		z01.PrintRune('0')
		return
	}

	n0 := n

	if n < 0 {
		n = int(-n)
	}

	var buf [20]byte // big enough for 64bit value base 10

	i := len(buf) - 1
	for n >= 10 {
		q := n / 10
		buf[i] = byte('0' + n - q*10)
		i--
		n = q
	}
	// n < 10
	if n0 < 0 {
		buf[0] = byte('-')
	}
	buf[i] = byte('0' + n)
	for _, v := range buf {
		z01.PrintRune(rune(v))
	}
}
