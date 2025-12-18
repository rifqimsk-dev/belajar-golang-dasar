package main

import "fmt"

func main() {
	type NoKTP string

	var ktpKu NoKTP = "11111111"

	var contoh string = "2222222"
	var ktpAing NoKTP = NoKTP(contoh)

	fmt.Println(ktpKu)
	fmt.Println(ktpAing)
}