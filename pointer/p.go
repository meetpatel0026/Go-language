// package main

// import "fmt"

// func main() {

// 	value := 10

// 	update(&value)

// 	fmt.Println(value)
// }

//	func update(n *int) {
//		*n = 999
//	}
package main

import "fmt"

func main() {

	value := 10

	update(value)

	fmt.Println(value)
}

func update(n int) {
	n = 999
}
