package main

import "fmt"

func main() {
	employee := map[string]string{
		"101": "Meet",
		"102": "Rahul ",
	}
	for id, name := range employee {
		fmt.Println(id, name)
	}
}
