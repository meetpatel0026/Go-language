package main

import "fmt"

func main() {
	slice := []int{3, 4, 5, 6, 7, 8}
	slice = append(slice, 1, 0, 9, 2)
	fmt.Println(slice)
}
