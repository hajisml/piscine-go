package main

import (
	"github.com/01-edu/z01"
)

func main() {
	// z01.PrintRune('a') -> 97
	// z01.PrintRune('z') -> 122

	for i := 97; i < 123; i++ {
		z01.PrintRune(rune(i))
	}

	z01.PrintRune('\n')
}

