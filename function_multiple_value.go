package main

import "fmt"

func getHello() (string, string, string) {
	return "Rifqi", "Rifaldi", "Putra"
}

func main() {
	firstName, _, lastName := getHello()
	fmt.Println(firstName, lastName)
}