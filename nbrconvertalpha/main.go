package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		return
	}
	inUppercase := false

	if args[0] == "--upper" {
		inUppercase = true
		args = args[1:]
	}

	for _, str := range args {
		pos := 0
		for j := 0; j < len(str); j++ {
			pos = pos*10 + int(str[j]-'0')
		}
		if pos >= 1 && pos <= 26 {
			if inUppercase {
				z01.PrintRune(rune(pos - 1 + 'A'))
				continue
			}
			z01.PrintRune(rune(pos - 1 + 'a'))
		} else {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
