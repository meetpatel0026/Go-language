package main

import "fmt"

func main() {
	str := "meet"
	str1 := &str
	fmt.Println(*str1)
}
