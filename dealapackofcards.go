package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	playerCount := 4
	cardsPerPlayer := 3

	index := 0
	for i := 1; i <= playerCount; i++ {
		fmt.Printf("Player %d: ", i)
		for j := 0; j < cardsPerPlayer; j++ {
			fmt.Printf("%d", deck[index])
			index++
			if j < cardsPerPlayer-1 {
				fmt.Printf(", ")
			}
		}
		z01.PrintRune('\n')
	}
}
