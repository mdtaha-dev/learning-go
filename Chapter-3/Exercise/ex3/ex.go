package main

import "fmt"

func main() {
	numbers := []int{2, 8, 4, 10, 3, 7, 1, 9}

	for i := range numbers {
		if numbers[i] > 5 {
			fmt.Println(numbers[i])
		}
	}
}
