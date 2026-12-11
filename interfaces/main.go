package main

import "fmt"

type bot interface {
	getGreeting() string
}

type spanishBot struct {}
type englishBot struct {}

func main() {
	sb := spanishBot{}
	eb := englishBot{}

	printGreeting(sb)
	printGreeting(eb)
}

func (englishBot) getGreeting() string {
	return "Hello!"
}

func (spanishBot) getGreeting() string {
	return "Hola!"
}


func printGreeting(sb bot) {
	fmt.Println(sb.getGreeting())
}

