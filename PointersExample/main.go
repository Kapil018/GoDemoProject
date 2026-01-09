package main

import "fmt"

func main() {
	s1 := student{
		name:  "Kapil",
		age:   28,
		email: "kapil@gmail.com",
	}
	studentPointer := &s1
	fmt.Printf("%p\n", studentPointer)
	fmt.Printf("%v\n", studentPointer)
	fmt.Printf("%+v\n", studentPointer)
	fmt.Println(studentPointer)
	s1.updateName("Vamsi")
	fmt.Println(s1)
	s2 := "Bharadwaj"
	tempPointer := &s2
	fmt.Println(tempPointer)

}
