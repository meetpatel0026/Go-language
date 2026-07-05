package main

import "fmt"

func main() {
	array := [...]int{5, 6, 7, 4, 3, 2, 1, 0}

	for i := 0; i < len(array); i++ {
		fmt.Println(array[i])
	}
}
