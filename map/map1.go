package main

import "fmt"

func main() {
	student := map[string]int{
		"math":    90,
		"science": 93,
	}
	fmt.Println(student["math"])
}
