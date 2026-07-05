package main

import "fmt"

func main() {
	array := [5]int{1, 2, 3, 4, 5}
	// for _, v := range array {
	// 	fmt.Println(v)
	// }
	for i := 0; i < len(array); i++ {
		fmt.Println(array[i])
	}
}
