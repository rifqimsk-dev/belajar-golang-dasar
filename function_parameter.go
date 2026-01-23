package main

import "fmt"

func name(firstName string, middleName string, lastName string) {
	fmt.Println("Hai nama saya adalah", firstName, middleName, lastName)
}

func main() {
	name("Sultan","Salahuddin","Al-ayyubi")
	name("Jaka","Sembung","Nugroho")
}