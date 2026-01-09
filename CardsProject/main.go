package main

import "fmt"

func main() {
	// cards := deck{"Ace", "Hearts"}
	// cards = append(cards, "Spades")
	//cards := newDeck()
	// //cards.print()
	// x, y := deal(cards, 4)
	// x.print()
	// fmt.Println()
	// y.print()
	// fmt.Println()
	// fmt.Println("********* Printing the deck converted to string *************** ")
	// fmt.Println()
	//resStr := cards.toString()
	// fmt.Println(resStr)
	// fmt.Println()
	// fmt.Println("******** Printing the Byte Value converted from string **********")
	// fmt.Println()
	//fmt.Println([]byte(resStr))
	//cards.saveToFile("MyCards")
	// s1 := newDeckFromFile("MyCard")
	// s1.print()

	// s2 := []int{1, 2, 3, 4, 5, 6, 7}
	// r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// randomValue := r.Intn(len(s2))
	// fmt.Println(randomValue)
	//cards.shuffleDeck()
	//cards.print()

	numbers := []int{0, 1, 2, 3, 4, 5, 6, 8, 9, 10}
	for i := range numbers {
		if numbers[i]%2 == 0 {
			fmt.Println("Even Number..")
		} else {
			fmt.Println("Odd Number...")
		}
	}

}
