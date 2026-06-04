package main

import "fmt"

type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

type contactInfo struct {
	email string
	zip   int
}

func main() {
	var bob person
	bob = person{
		firstName: "Bob",
		lastName:  "Smith",
		contact: contactInfo{
			email: "google.gov",
			zip:   99999,
		},
	}

	// bobPointer := &bob
	bob.updateName("Steve")
	bob.print()
}

func (p *person) updateName(newFirstName string) {
	(*p).firstName = newFirstName
}

func (p person) print() {
	fmt.Printf("%+v", p)
}
