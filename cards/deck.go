package main

import "fmt"

type deck []string

func newDeck() deck {
	newDeck := deck{"Ace of Spades", "Ten of Hearts"}
	return newDeck
}

func (d deck) print() {
	for _, card := range d {
		fmt.Println(card)
	}
}
