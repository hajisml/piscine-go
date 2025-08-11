package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("File name missing")
		return
	}
	if len(args) > 1 {
		fmt.Println("Too many arguments")
		return
	}

	file, err := os.Open(args[0])
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		return
	}
	defer file.Close()

	content, _ := io.ReadAll(file)

	fmt.Println(string(content))
}
