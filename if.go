package main

import "fmt"

func main() {
	status := "Lajang"

	if status == "Lajang" {
		fmt.Println("Kamu Jomblo")
	} else {
		fmt.Println("Selamat kamu tidak jomblo")
	}

	name := "Rifqis"
	if length := len(name); length <= 5 {
		fmt.Println("Panjang nama sudah sesuai")
	} else {
		fmt.Printf("Nama terlalu panjang, nama anda memiliki %d karakter", length)
	}
}