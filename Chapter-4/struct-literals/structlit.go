package main

import "fmt"

type Employees struct {
	name     string
	age      int
	isRemote bool
}

func main() {
	employee1 := Employees{
		name:     "Taha",
		age:      21,
		isRemote: true,
	}

	fmt.Println(employee1)

	job := struct {
		role   string
		salary int
	}{
		role:   "SDE 1",
		salary: 500000,
	}

	fmt.Println(job)
}
