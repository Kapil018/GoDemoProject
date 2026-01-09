package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	d := newDeck()
	if len(d) != 16 {
		t.Errorf("Expected deck length of 16, but got %v", len(d))
	}
}
func TestFirstCardFromDeck(t *testing.T) {
	d := newDeck()
	if d[0] != "Spades of Ace" {
		t.Errorf("Expected Spades of Ace but got %v", d[0])
	}

}

func TestSaveToDeckAndNewDeckFromFile(t *testing.T) {
	//create a new deck
	deck := newDeck()
	//save the Deck to file
	deck.saveToFile("_decktesting")

	//load the deck from file

	loadedDeck := newDeckFromFile("_decktesting")
	if len(loadedDeck) != 16 {
		t.Errorf("Expected deck length of 16, but got %v", len(loadedDeck))
	}

	// delete the file from the hard disk
	os.Remove("_decktesting")

}
