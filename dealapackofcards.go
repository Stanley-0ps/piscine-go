package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	playerCount := 4
	cardsPerPlayer := len(deck) / playerCount

	for i := 0; i < playerCount; i++ {
		fmt.Printf("Player %d: ", i+1)
		for j := 0; j < cardsPerPlayer; j++ {
			fmt.Printf("%d", deck[i*cardsPerPlayer+j])
			if j < cardsPerPlayer-1 {
				fmt.Printf(", ")
			}
		}
		z01.PrintRune('\n')
	}
}
