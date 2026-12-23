package main

import "fmt"

func needInt(x int) int {
	return x + 5
}

func main() {
	const num = 10
	fmt.Print(needInt(num))
}
