package main

import (
	"fmt"
	"net/http"
)

func main() {
	sites := []string{
		"https://google.com",
		"https://facebook.com",
		"https://instagram.com",
		"https://amazon.com",
		"https://go.dev/",
	}

	c := make(chan string)

	for _, site := range sites {
		go getStatus(site, c)
	}

	fmt.Println(<- c)
}

func getStatus(url string, c chan string) {
	resp, err := http.Get(url)
	if err != nil {
		// fmt.Println("Error trying to get: ", url)
		c <- "Error trying to get: "+ url
	}

	// fmt.Println(resp.Status, " ", url)
	c <- resp.Status + " " + url

}
