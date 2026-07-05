package main

import "fmt"

func main() {
	array := [...]int{4, 5, 1, 2, 9, 10}
	largest := array[0]
	slargest := array[0]
	for _, v := range array {
		if v > largest {
			slargest = largest
			largest = v
		}
	}
	fmt.Println(slargest)
}
