package main

func main() {
	deck := newDeck()

	hand, restOfDeck, err := deal(deck, 4)
	if err != nil {
		panic("something went wrong")
	}

	hand.print()

	restOfDeck.print()

}