package main

import "fmt"

func main() {
	data := map[string]string{
		"name":    "meet",
		"surname": "patel",
		"roll":    "46",
		"marks":   "100",
	}

	fmt.Println(data["marks"])
	delete(data, "marks")
	fmt.Println(data)
}
