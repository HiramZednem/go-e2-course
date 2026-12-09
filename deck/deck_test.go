package main

import (
	"slices"
	"testing"
)

func TestNewDeck(t *testing.T) {
	deck := newDeck()
	deckLen := len(deck)

	if ( deckLen != 12) {
		t.Errorf("Expected to have a deck lenght of 12, got: %d", deckLen)
	}

	expectedFirstCard := "As of Clubs"
	gotFirstCard := deck[0]
	assert(expectedFirstCard, gotFirstCard, t)

	expectedLastCard := "Two of Diamonds"
	gotLastCard := deck[deckLen-1]
	assert(expectedLastCard, gotLastCard, t)


}

func assert(expected, got string, t *testing.T) {
	t.Helper()

	if(expected != got) {
		t.Errorf("Expected: %s got: %s", expected, got)
	}
}

func TestDeal(t *testing.T) {
	deck := []string{"1","2","3"}
	expectedNewDeck := []string{"1","2"}
	expectedRestOfDeck := []string{"3"}

	resultNewDeck, resultRestOfDeck, _ := deal(deck, 2)

	if !slices.Equal(expectedNewDeck, resultNewDeck){
		t.Errorf("Deck: %v, expected: %v, got: %v", deck, expectedNewDeck, resultNewDeck)
	}

	if !slices.Equal(expectedRestOfDeck, resultRestOfDeck){
		t.Errorf("Deck: %v, expected: %v, got: %v", deck, expectedRestOfDeck, resultRestOfDeck)
	}
}

func TestSaveToFileAndNewDeckFromFile(t *testing.T) {
	deck := newDeck()

	location := t.TempDir() + "/my_deck.txt"
	deck.saveToFile(location)

	loadedDeck := newDeckFromFile(location)

	expectedLen := 12
	gotLen :=len(loadedDeck)
	if gotLen != expectedLen {
		t.Errorf("Deck expected to have %v, got %v", expectedLen, gotLen)
	}

}