package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter some input")

	input, _ := reader.ReadString('\n')
	fmt.Println(input)
	fmt.Printf("type of input is %T", input)
}
