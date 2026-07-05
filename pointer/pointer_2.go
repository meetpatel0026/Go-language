package main

import "fmt"

func main() {
	// 2. Change value using pointer
	a := 20
	b := &a
	*b = 100
	fmt.Println(a)
}
