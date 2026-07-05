package main

import "fmt"

func main() {
	num := 10
	fmt.Println(num)
	changeValue(&num)
	fmt.Println(num)
}

func changeValue(n *int) {
	*n = 5000
}
