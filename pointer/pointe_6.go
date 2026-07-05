package main

import "fmt"

func main() {
	a := 10
	b := 20
	parray := []*int{&a, &b}
	fmt.Println(parray)
}
