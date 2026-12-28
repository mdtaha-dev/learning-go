package main

import "fmt"

func main() {
	var ages [3]int
	ages[0] = 10
	ages[1] = 3
	ages[2] = 25

	fmt.Println(ages)

	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(primes)
}
