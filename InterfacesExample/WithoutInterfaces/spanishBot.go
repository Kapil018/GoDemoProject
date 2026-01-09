package main

import "fmt"

type spanishBot struct{}

func (sb spanishBot) getGreeting() string {
	return "Hola, from SB!!"
}

func printGreetings(sb spanishBot) {
	fmt.Println(sb.getGreeting())
}
