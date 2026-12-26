package main

import "fmt"

type Details struct {
	name string
	age  int
}

func main() {
	d := Details{"Taha", 21}
	p := &d
	p.age = 100
	fmt.Println(d)
}
