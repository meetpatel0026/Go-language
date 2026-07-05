package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	var user User
	user.Name = "MNeet"
	user.Age = 27
	fmt.Println(user)
}
