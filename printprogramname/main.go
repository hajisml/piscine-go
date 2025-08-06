package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	programName := args[0]

	for _, ch := range programName {
		z01.PrintRune(ch)
		z01.PrintRune('\n')
	}
}
