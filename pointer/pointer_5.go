package main

import "fmt"

func main() {
	type User struct {
		Name string
	}
	u := User{Name: "meet"}
	fmt.Println(u.Name)
	up := &u

	fmt.Println(up.Name)
}
