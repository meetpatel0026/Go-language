package main

import "fmt"

func main() {
	array := [10]int{5, 7, 8, 3, 4, 9, 1, 390, 34, 26}
	number := 26
	for i, v := range array {
		if number == v {
			fmt.Println("Number ", number, " at index: ", i)
		}
	}
}
