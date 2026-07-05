package main

import "fmt"

func main() {
	slice := []int{1, 5, 4}

	slice = append(slice, 3)
	fmt.Println(slice)
}
