package main

import "fmt"

func main() {
	// var array [5]int
	array := [5]int{3, 5, 2, 6, 7}
	min := array[0]
	for _, v := range array {
		if v < min {
			min = v
		}
	}
	fmt.Println("Min element is", min)
}
