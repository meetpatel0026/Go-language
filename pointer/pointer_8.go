package main

import "fmt"

func main() {
	x1 := 1
	y1 := 2

	swap(&x1, &y1)

	fmt.Println(x1, y1)
}

func swap(a *int, b *int) {
	temp := *a
	*a = *b
	*b = temp

}
