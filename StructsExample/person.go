package main

import "fmt"

type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

func (p person) print() {
	fmt.Println(p)
}

func (p person) updateName(updatedName string) {
	p.firstName = updatedName
}
