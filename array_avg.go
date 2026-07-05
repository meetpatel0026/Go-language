package main

import "fmt"

func main() {
	array := [5]int{3, 5, 6, 7, 8}
	sum := 0
	for _, v := range array {
		sum += v
	}
	avg := sum / len(array)
	fmt.Println(avg)
}
