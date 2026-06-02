package main

func main() {
	// dealer := newDeck()
	// dealer.saveToFile("saveDeck")

	// loadDeck := loadDeck("saveDeck")
	// loadDeck.print()

	dealer := newDeck()
	dealer.shuffle()
	dealer.print()
}
