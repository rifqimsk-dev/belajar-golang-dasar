package main

import "fmt"

func myName() (firstName, middleName, lastName string) {
	firstName = "Rifqi"
	middleName = "Ahmad"

	return firstName, middleName, lastName
}

func main() {
	a, b, c := myName()
	fmt.Println(a,b,c)
}