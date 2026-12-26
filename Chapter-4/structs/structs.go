package main

import "fmt"

type Details struct {
	name string
	age  int
}

func main() {
	fmt.Println(Details{"Taha", 21})
	newDetails := Details{"Hitler", 25}
	fmt.Println(newDetails)
}
