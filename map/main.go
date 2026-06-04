package main

import (
	"fmt"
)

func main() {
	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#4bf745",
	}
	colors["white"] = "#ffffff"

	// delete(colors, "red")

	printMap(colors)
}

/**
* Map vs Struct
* Map - all keys must be same type, all values must be same type. Struct - values can be of different type
* Map - keys are indexed, can be iterated. Structs don't support index
* Map - reference type, Struct - value type
*
**/

func printMap(c map[string]string) {
	for key, val := range c {
		fmt.Println("value for", key, "is", val)
	}
}
