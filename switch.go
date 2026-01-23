package main

import "fmt"

func main() {
	nama := "Andi"

	switch nama {
	case "Andi":
		fmt.Println("Hallo andi")
	case "Rifal":
		fmt.Println("Hai rifal")
	case "Rifqi":
		fmt.Println("hai rifqi")
	default :
		fmt.Println("Saya tidak kenal")
	}

	nim := "E111800261"

	switch length := len(nim); length > 9 {
	case true :
		fmt.Println("NIM terlalu panjang")
	case false :
		fmt.Println("NIM sesuai")
	}

	length := len(nim)

	switch {
	case length > 9 :
		fmt.Println("NIM terlalu panjang")
	default :
		fmt.Println("NIM sesuai")
	}
}