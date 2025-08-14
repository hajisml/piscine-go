package main

import (
	"os"
)

func ToNum(s string) int {
	result := 0
	isNeg := false

	if s[0] == '-' {
		isNeg = true
		s = s[1:]
	}

	for _, nbr := range s {
		result = 10*result + int(nbr-'0')
	}

	if isNeg {
		return -result
	}
	return result
}

func main() {
	if len(os.Args[1:]) != 3 {
		return
	}
	args := os.Args[1:]

	for i, nbr := range args[0] {
		if i == 0 && nbr == '-' {
			continue
		}
		if nbr < '0' || nbr > '9' {
			return
		}
	}
	for i, nbr := range args[2] {
		if i == 0 && nbr == '-' {
			continue
		}
		if nbr < '0' || nbr > '9' {
			return
		}
	}

	a := ToNum(args[0])
	b := ToNum(args[2])
	result := 0

	switch args[1] {
	case "+":
		result = a + b
		println(result)
		return
	case "-":
		result = a - b
		println(result)
		return
	case "/":
		if b == 0 {
			println("No division by 0")
			return
		}
		result = a / b
		println(result)
	case "*":
		result = a * b
		println(result)
	case "%":
		if b == 0 {
			println("No modulo by 0")
			return
		}
		result = a % b
		println(result)
	default:
		return
	}
}
