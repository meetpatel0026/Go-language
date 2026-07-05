package main

import "fmt"

func main() {
	array := [5]int{4, 3, 6, 7, 4}
	array1 := [5]int{4, 3, 6, 7, 4}
	fmt.Println(array == array1)
}
