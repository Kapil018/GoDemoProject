package main

import "fmt"

func main() {
	sb := spanishBot{}
	eb := englishBot{}
	printGreeting(sb)
	printGreeting(eb)
}
func printGreeting(b bot) {
	fmt.Println(b.getGreeting())
}
