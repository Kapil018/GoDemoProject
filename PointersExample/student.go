package main

type student struct {
	name  string
	age   int
	email string
}

func (studentPointer *student) updateName(newName string) {
	studentPointer.name = newName
}
