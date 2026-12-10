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

	punteroAhiram := &hiram
	punteroAhiram.updateName("puntero")

	hiram.print()

	mySlice := make([]int, 10)
	mySlice[0] = 1
	mySlice[1] = 2
	updateSlice(mySlice)

	fmt.Println(mySlice)
}

func updateSlice(slice []int) {
	slice[0] = 4
	slice[7] = 8
	slice = append(slice, 3)
}

func (p *person) updateName(newName string) {
	(*p).firstName = newName
	p.firstName = newName
}

func (p person) print() {
	// fmt.Printf("%+v\n", p)
}