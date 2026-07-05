package main

import "fmt"

func main() {
	array := [...]int{33, 11, 22}

	for index, value := range array {
		fmt.Println(index, value)
	}

}
