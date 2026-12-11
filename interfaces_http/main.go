package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	r, err := http.Get("https://api.dictionaryapi.dev/api/v2/entries/en/test")
	if err != nil {
		fmt.Println("Something went wrong: ", err)
		os.Exit(1)
	}

	// body, err := io.ReadAll(r.Body)
	// fmt.Printf("%+v",string(body))

	lw := logWriter{}

	io.Copy(lw, r.Body)
	
}

type logWriter struct {}

func (logWriter) Write(bs []byte) (int, error) {
	fmt.Println(string(bs))
	fmt.Println("Number of bytes proccesed: ", len(bs))
	return len(bs), nil
}


