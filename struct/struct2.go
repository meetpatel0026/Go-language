package main

import "fmt"

type User struct {
	Name    string
	Age     int
	MNumber int
	Email   string
	Id      int
}

func main() {
	user := User{
		Name:    "Meet",
		Age:     27,
		MNumber: 7878787878,
		Email:   "meet@yopmail.com",
		Id:      11,
	}
	fmt.Println(user.Name, user.Email)
}
