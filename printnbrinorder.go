package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}
	runesN := []rune{}
	for n/10 != 0 {
		runesN = append(runesN, rune(n%10)+'0')
		n = n / 10
	}
	runesN = append(runesN, rune(n%10)+'0')
	for range runesN {
		for j := 0; j < len(runesN)-1; j++ {
			if runesN[j] > runesN[j+1] {
				runesN[j], runesN[j+1] = runesN[j+1], runesN[j]
			}
		}
	}
	for _, num := range runesN {
		z01.PrintRune(num)
	}
}
