package main

import (
	"fmt"
	"net/http"
)

func main() {
	links := []string{
		"https://www.google.com/",
		"https://amazon.in/",
		"https://www.primevideo.com/movie",
		"https://www.youtube.com/",
	}
	c := make(chan string)
	for _, link := range links {
		go checkLink(link, c)
	}
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	for i := 0; i < len(links); i++ {
		checkLink(<-c, c)
	}
}
func checkLink(link string, c chan string) {
	_, err := http.Get(link)
	if err != nil {
		//fmt.Println("Code: ", resp.StatusCode, " ", "Status: ", resp.Status)
		fmt.Println(link, " is down!!")
		c <- link
		return
	}
	//fmt.Println("Code: ", resp.StatusCode, " ", "Status: ", resp.Status)
	fmt.Println(link, " is up and running!!")
	c <- link
}
