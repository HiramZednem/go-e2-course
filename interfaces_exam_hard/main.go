package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Filename should be passed as an argument")	
		fmt.Println("Try to run: go run main.go <filename>")	
		os.Exit(1)
	}

	fileName := os.Args[1]

	fileData, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Something went wrong: ", err)
	}

	io.Copy(os.Stdout, fileData)
}
