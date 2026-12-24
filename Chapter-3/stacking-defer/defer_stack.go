package main

import "fmt"

func main() {
	fmt.Println("This will be execured first")

	defer fmt.Println("This will be execured last")

	fmt.Println("This will be executed in the middle")
}
