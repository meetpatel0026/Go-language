package main

import "fmt"

func main() {
	words := []string{"go", "php", "go", "node"}

	count := make(map[string]int)

	for _, word := range words {
		count[word]++
	}

	fmt.Println(count)
}
