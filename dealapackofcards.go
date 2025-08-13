package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	for i := 1; i <= 4; i++ {
		fmt.Printf("Player %v: ", i)
		for j := 0; j < 3; j++ {
			if j < 2 {
				fmt.Printf("%v, ", deck[j])
				continue
			}
			fmt.Printf("%v", deck[j])
		}
		z01.PrintRune('\n')
		deck = deck[3:]
	}
}
