package main

import "fmt"

func main() {
	array := [5]int{5, 6, 4, 3, 2}
	var sum int
	for _, v := range array {
		sum += v
	}
	fmt.Println("Total Sum : ", sum)
}
