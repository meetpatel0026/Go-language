package main

import "fmt"

func main() {
	val := 100
	p1 := &val
	p2 := &p1

	fmt.Println(**p2)
}
