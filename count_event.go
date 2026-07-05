package main

import "fmt"

func main() {
	array := [5]int{2, 6, 5, 3, 4}
	var count int
	for _, v := range array {
		if v%2 == 0 {
			count++
		}
	}
	fmt.Println(count)
}
