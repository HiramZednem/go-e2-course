// You can edit this code!
// Click here and start typing.
package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
)

type deck []string

func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}

func (d deck) toString() string {
	return strings.Join([]string(d),",")
}

func (d deck) saveToFile(name string) error {
	return os.WriteFile(name, []byte(d.toString()), 0666)
}

func (d deck) shuffle() {
	for i := range d {
		newPos := rand.IntN(len(d))
		d[i], d[newPos] = d[newPos], d[i];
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

func newDeckFromFile(filename string) deck {
	// TODO: implement
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Something went wrong", err)
		os.Exit(1)
	}

	
	return deck(strings.Split(string(data), ","))
}

func deal(d deck, size int) (newDeck, restOfDeck deck, err error) {
	if (size > len(d)) {
		return nil, nil, errors.New("size should be <= of deck len")
	}

	return d[:size], d[size:], nil
}