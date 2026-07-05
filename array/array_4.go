package main

import "fmt"

func main() {
	array := [...]int{1, 4, 6, 8, 9, 2, 1, 3}

	array[0] = 3

	fmt.Println(array)
}
