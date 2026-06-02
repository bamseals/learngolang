package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	newDeck := newDeck()

	if len(newDeck) != 52 {
		t.Errorf("Expected deck length of 52 but got %v", len(newDeck))
	}

	if newDeck[0] != "Two of Hearts" {
		t.Errorf("First card expected to be Two of Hearts, instead got %v", newDeck[0])
	}

	if newDeck[len(newDeck)-1] != "Ace of Clubs" {
		t.Errorf("First card expected to be Ace of Clubs, instead got %v", newDeck[len(newDeck)-1])
	}
}

func TestSaveAndLoadDeckFromFile(t *testing.T) {
	testFileName := "_decktest"
	newDeck := newDeck()

	os.Remove(testFileName)

	newDeck.saveToFile(testFileName)

	loadedDeck := loadDeck(testFileName)

	if len(loadedDeck) != 52 {
		t.Errorf("Expected loading deck with 52 cards, instead got %v", len(newDeck))
	}

	os.Remove(testFileName)
}
