package main

import "fmt"

func main() {
	slice_1 := []int{1, 2, 3, 4, 5}
	for index, value := range slice_1 {

		fmt.Println(index, value)
	}

	var slice_2 []int
	fmt.Println(slice_2 == nil)
}
