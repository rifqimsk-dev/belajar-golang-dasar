package main

import "fmt"

func sayHelloWithFilter2(name string, filter func(string) string) {
	filteredName := filter(name)
	fmt.Println("Hello", filteredName)
}

func spam2(name string) string {
	if name == "Anjing" {
		return "..."
	} else {
		return name
	}
}

func main() {
	sayHelloWithFilter2("Anjing", func(name string) string {
		if name == "Anjing" {
			return "kasar bgt"
		} else {
			return name
		}
	})
}