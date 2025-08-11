package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func Itoa(num int) string {
	strNum := ""

	for num >= 10 {
		strNum = string(rune(num%10)+'0') + strNum
		num = num / 10
	}

	strNum = string(rune(num)+'0') + strNum
	return strNum
}

func printStr(s string) {
	for _, letter := range s {
		z01.PrintRune(letter)
	}
}

func main() {
	points := &point{}

	setPoint(points)

	pointX := "x = " + Itoa(points.x)
	pointY := "y = " + Itoa(points.y)

	printStr(pointX)
	printStr(", ")
	printStr(pointY)
	printStr("\n")
}
