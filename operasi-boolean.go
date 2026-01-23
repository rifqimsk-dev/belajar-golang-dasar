package main

import "fmt"

func main() {
	nilaiUts := 85
	nilaiUas := 81

	lulusUts := nilaiUts > 80
	lulusUas := nilaiUas > 80

	hasil := lulusUts && lulusUas

	fmt.Println(hasil)
}