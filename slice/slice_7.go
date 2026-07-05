package main

import "fmt"

func main() {
	s9 := []int{1, 2, 3, 4}
	index := 1
	s9 = append(s9[:index], s9[index+1:]...)
	fmt.Println(s9)
}
