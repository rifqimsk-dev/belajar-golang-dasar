package main

import "fmt"

func main() {
	counter := 1

	for counter <= 10 {
		fmt.Println("No urut ke ", counter)
		counter++
	}

	fmt.Println("----------------------------")

	for i:=0; i < 10; i++ {
		fmt.Println("No ", i)
	}

	products := []string {"Laptop","Printer","Mouse","Keyboard","WiFi"}

	for i := 0; i < len(products); i++ {
		fmt.Println("Produk", products[i])
	}

	fmt.Println("============================")

	for _, name := range products {
		fmt.Println(name)
	}
}