package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

// This is like creating a class in Java
type deck []string

/*
We call it as a receiver function in Go
*/
// this is a like a method in a class
func (d deck) print() {
	for i, v := range d {
		fmt.Println(i, " ", v)
	}
}
func newDeck() deck {
	var cards deck
	cardSuits := []string{"Spades", "Clubs", "Hearts", "Diamonds"}
	var cardValues []string = []string{"Ace", "Two", "Three", "Four"}

	//Iterate on cardSuits and cardValues and fill the cards
	for _, suits := range cardSuits {
		for _, values := range cardValues {
			cards = append(cards, suits+" of "+values)
		}
	}
	return cards
}
func deal(cards deck, handSize int) (deck, deck) {
	hand := cards[0:handSize]
	remainingCards := cards[handSize:]
	return hand, remainingCards
}

// Note : Either I can use the receiver function or the normal function
// Receiver Function
func (cards deck) toString() string {
	// 1- Converting deck to []string (slice of string)
	// var temp1 []string
	// for _, v := range cards {
	// 	temp1 = append(temp1, v)
	// }

	var temp1 []string
	temp1 = []string(cards)

	// Using join function

	//2- Converting []string(slice of string) to string
	var temp2 string = ""
	for _, v := range temp1 {
		temp2 = temp2 + " " + v
	}

	var temp3 string = strings.Join(temp1, ",")
	return temp3
}

// Normal Function
func toString(cards deck) string {
	// 1- Converting deck to []string (slice of string)
	var temp1 []string
	for _, v := range cards {
		temp1 = append(temp1, v)
	}

	//2- Converting []string(slice of string) to string
	var temp2 string = ""
	for _, v := range temp1 {
		temp2 = temp2 + " " + v
	}
	return temp2
}

func (cards deck) saveToFile(fileName string) error {
	return os.WriteFile(fileName, []byte(cards.toString()), 0666)
}

func newDeckFromFile(fileName string) deck {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error is: ", err)
		os.Exit(1) // conventionally non zero indicates there is an error in our program
	}
	var s1 string
	s1 = string(data)
	s2 := strings.Split(s1, ",")
	s3 := deck(s2)
	return s3
}

func (cards deck) shuffleDeck() {
	l := len(cards)
	for i := range cards {
		value := rand.Intn(l)
		cards[i], cards[value] = cards[value], cards[i]
	}

}
