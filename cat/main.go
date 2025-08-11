package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args[1:]) == 0 {
		io.Copy(os.Stdout, os.Stdin)
	}

	for _, file := range os.Args[1:] {
		fileOpen, err := os.Open(file)
		if err != nil {
			errorMsg := "ERROR: " + err.Error()
			for _, letter := range errorMsg {
				z01.PrintRune(letter)
			}
			z01.PrintRune('\n')
			os.Exit(1)
		}
		defer fileOpen.Close()

		content, _ := io.ReadAll(fileOpen)
		for _, word := range content {
			z01.PrintRune(rune(word))
		}
	}
}
