package main

import "fmt"

func main() {
	// inisialisasi tipe data
	var name string

	// tanpa inisialisasi tipe data
	var address = "Pandeglang"
	
	name = "Rifqi Rifaldi"
	fmt.Println(name)
	
	name = "Suri Salbi"
	fmt.Println(name)
	
	fmt.Println(address)

	// tanpa menggunakan var
	email := "surisalbi303@gmail.com"
	fmt.Println(email)
	
	email = "rifqirifaldi94@gmail.com"
	fmt.Println(email)

	var (
		firstName = "Salahuddin"
		middleName = "Al-ayyubi"
		lastName = "Syrkuh"
	)

	fmt.Println("Halo, nama saya ", firstName, middleName, lastName)
}