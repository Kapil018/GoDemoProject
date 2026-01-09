package main

import "fmt"

func main() {
	map1 := map[string]string{}
	map1["r"] = "red"
	map1["y"] = "yellow"
	map1["b"] = "blue"
	//fmt.Println(map1)

	//var map2 map[string]string
	//fmt.Println(map2) // empty map

	//map3 := make(map[string]string)
	//fmt.Println(map3) // another declaration for an empty map
	printMap(map1)

}

// Iteration on Maps
func printMap(mapName map[string]string) {
	for key, val := range mapName {
		fmt.Println(key, ",", val)
	}

}
