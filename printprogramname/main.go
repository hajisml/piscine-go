package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	programName := args[0]

	for i, ch := range programName {
		if i > 1 {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
}
