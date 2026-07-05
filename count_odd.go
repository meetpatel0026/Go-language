package main

import "fmt"

func main() {
	var count int
	array := [5]int{5, 4, 1, 7, 8}
	for _, v := range array {
		if v%2 != 0 {
			count++
		}
	}
	fmt.Println(count)
}
