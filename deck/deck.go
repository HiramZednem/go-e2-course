// You can edit this code!
// Click here and start typing.
package main

import (
	"errors"
	"fmt"
)

type deck []string

func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}

func newDeck() deck {
	cardSuits := []string{"Clubs", "Spades", "Hearts", "Diamonds"}
//	cardValues := []string{"As", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Teen", "Jack", "Queen", "King"}
	cardValues := []string{"As", "One", "Two"}

	var d deck

	for _, suit := range cardSuits {
		for _, value := range cardValues {
			d = append(d, fmt.Sprintf("%s of %s", value, suit))
		}
	}
	return d
}

func deal(d deck, size int) (newDeck, restOfDeck deck, err error) {
	if (size > len(d)) {
		return nil, nil, errors.New("size should be <= of deck len")
	}

	return d[:size], d[size:], nil
}