package main

import "fmt"

func main() {
	const firstName string = "Rifqi"
	const lastName = "Rifaldi"

	const (
		email = "rifaldi@gmail.com"
		telepon = "085238782323"
	)

	fmt.Println("Halo, saya adalah ", firstName, lastName)
	fmt.Println(email)
	fmt.Println(telepon)
}