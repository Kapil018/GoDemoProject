package main

import "fmt"

type englishBot struct{}

func (eb englishBot) getGreeting() string {
	return "Hello, Hi from EB!!!"
}
func printGreeting(eb englishBot) {
	fmt.Println(eb.getGreeting())
}
