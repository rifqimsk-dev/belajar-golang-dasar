package main

import "fmt"

func endApp() {
	fmt.Println("Selesai...")
	message := recover()
	fmt.Println("Terjadi error", message)
}

func runApp(error bool) {
	defer endApp()

	if error {
		panic("Ups error")
	}
}

func main() {
	runApp(true)
	fmt.Println("Hai rifaldi")
}