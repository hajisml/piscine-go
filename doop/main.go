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

func ToStr(num int) string {
	result := ""
	isNeg := false

	if num < 0 {
		isNeg = true
		num = -num
	}

	for num >= 10 {
		result = string(rune(num%10)+'0') + result
		num = num / 10
	}
	result = string(rune(num)+'0') + result

	if isNeg {
		return "-" + result
	}
	return result
}

func main() {
	if len(os.Args[1:]) != 3 {
		return
	}
	args := os.Args[1:]

	if len(args[0]) > 18 || len(args[2]) > 18 {
		return
	}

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
		os.Stdout.WriteString(ToStr(result) + "\n")
		return
	case "-":
		result = a - b
		println(result)
		os.Stdout.WriteString(ToStr(result) + "\n")
		return
	case "/":
		if b == 0 {
			msg := "No division by 0\n"
			os.Stdout.WriteString(msg)
			return
		}
		result = a / b
		os.Stdout.WriteString(ToStr(result) + "\n")
		return
	case "*":
		result = a * b
		os.Stdout.WriteString(ToStr(result) + "\n")
		return

	case "%":
		if b == 0 {
			msg := "No modulo by 0\n"
			os.Stdout.WriteString(msg)
			return
		}
		result = a % b
		os.Stdout.WriteString(ToStr(result) + "\n")
		return
	default:
		return
	}
}
