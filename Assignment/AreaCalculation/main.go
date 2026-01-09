package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// s1 := square{sideLength: 1.5}
	// t1 := triangle{
	// 	base:   1.0,
	// 	height: 2.0,
	// }
	//fmt.Println(os.Args[1])
	val, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Println("Invalid Input entered!!!")
		os.Exit(69)
	}
	s1 := square{sideLength: val}
	// print(t1)
	print(s1)
	//strconv.ParseFloat()

}

func print(s shape) {
	ans := s.printArea()
	fmt.Println(ans)
}
