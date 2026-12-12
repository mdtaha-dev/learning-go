package main

import "fmt"

func rectangle(width, height int) (area, parimeter int) {
	area = width * height
	parimeter = 2 * (width + height)
	return
}

func main() {
	a, p := rectangle(10, 20)
	fmt.Println("Area:", a, "Perimeter:", p)
}
