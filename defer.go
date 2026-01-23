package main

import "fmt"

func logging() {
	fmt.Println("Selesai...")
}

func runApps() {
	defer logging()
	fmt.Println("Aplikasi dijalankan")
}

func main() {
	runApps()
}