package main

import "fmt"

func main() {
	var (
		nilai1 int
		nilai2 int
	)

	fmt.Print("Masukkan nilai 1: ")
	fmt.Scan(&nilai1)
	fmt.Print("Masukkan nilai 2: ")
	fmt.Scan(&nilai2)
	hasil := nilai1 + nilai2
	fmt.Print("Hasil: ", hasil)
}
