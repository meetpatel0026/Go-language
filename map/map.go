package main

import "fmt"

func main() {
	meet := map[string]string{
		"name": "Meet",
		"age":  "27",
	}
	id, ok := meet["name"]
	if ok {
		fmt.Println(id, "Found")
	} else {
		fmt.Println(id, "not found")
	}
}
