package main

import "fmt"

type Details struct {
	name string
	age  int
}

func main() {
	v := Details{"Taha", 21}
	v.age = 22
	fmt.Println(v.age, v.name)
}
