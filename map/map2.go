package main

import "fmt"

func main() {
	address := map[string]string{
		"city":  "Valsad",
		"state": "Gujarat",
	}
	address["near"] = "Near vapi"
	fmt.Println(address)
}
