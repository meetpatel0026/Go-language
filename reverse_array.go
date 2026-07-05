package main

import "fmt"

func main() {
	array := [10]int{3, 5, 6, 7, 8, 9, 1, 2, 3, 4}
	var array_1 [len(array)]int
	j := 0
	for i := len(array) - 1; i >= 0; i-- {
		array_1[j] = array[i]
		j++

	}
	fmt.Println(array, array_1)
}
