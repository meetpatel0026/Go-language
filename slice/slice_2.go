package main

import "fmt"

func main() {
	slice := make([]int, 5, 1000)
	fmt.Println(cap(slice), len(slice))
}
