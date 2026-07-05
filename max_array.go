package main

import "fmt"

func main() {
	array := []int{55, 4, 5, 6, 7, 8}
	max := array[0]
	for _, v := range array {
		if v > max {
			max = v
		}
	}
	fmt.Println("max elelment is", max)
}
