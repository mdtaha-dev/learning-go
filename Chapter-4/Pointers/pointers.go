package main

import "fmt"

func main() {
	var age int
	age = 42
	fmt.Println(age)

	var pointer *int = &age
	*pointer = 100
	fmt.Println(pointer)
	fmt.Println(age)
}
