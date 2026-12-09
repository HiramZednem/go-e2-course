package main

import "fmt"

func main() {
	cards := newDeckFromFile("test")
	cards.shuffle()
	fmt.Println(cards)
	
}