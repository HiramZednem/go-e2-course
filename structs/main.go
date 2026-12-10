package main

import "fmt"


type person struct {
	firstName string
	lastName string
	contactInfo
}

type contactInfo struct {
	email string
	zipcode int
}

func main() {
	// hiram := new(person)
	// hiram := person{}
	// hiram := person{"Hiram", "Mendez"}
	hiram := person{
		firstName: "Hiram", 
		lastName: "Mendez",
		contactInfo: contactInfo{
			email: "hiram@gmail.com",
			zipcode: 12345,
		},
	}
	
	hiram.print()

}

func (p person) print() {
	fmt.Printf("%+v", p)
}