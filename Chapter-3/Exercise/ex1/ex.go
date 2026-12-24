package main

import "fmt"

func OddEven(x int) string {
	if x%2 == 0 {
		return fmt.Sprintf("%d is Even", x)
	} else {
		return fmt.Sprintf("%d is Odd", x)
	}
}

func main() {
	fmt.Print(OddEven(11))
}
