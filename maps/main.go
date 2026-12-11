package main

import "fmt"

func main() {
	// myMap := map[string]string{
	// 	"red":   "#FF0000",
	// 	"green": "#00FF00",
	// 	"blue":  "#0000FF",
	// }

	colors := make(map[int]string)

	colors[0] = "red"
	colors[1] = "green"

	delete(colors, 0)
	fmt.Print(colors)
}