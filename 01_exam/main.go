package main

import "fmt"

// even or odd

func main() {
	s := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for _, element := range s {
		if element % 2 == 0 {
			fmt.Println("even")
		} else {
			fmt.Println("odd")
		}
	}
}