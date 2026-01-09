package main

func main() {
	p1 := person{
		firstName: "Kapil Vamsi",
		lastName:  "Choudoor",
		contact: contactInfo{
			email:   "kapil@gamil.com",
			zipCode: 500017,
		},
	} // one way of initializing the properties in a struct
	newName := "Kapil Bharadwaj"
	p1.updateName(newName)
	p1.print()

	// p2 := person{"Mahesh",  "Chary"} // second way of initializing the properties in a struct
	// p2.firstName = "Maheswara"
	// fmt.Println(p2)

	// var p3 person // third way of initializing the properties in a struct, but Go compiler assigns default values
	// fmt.Println(p3)

}
