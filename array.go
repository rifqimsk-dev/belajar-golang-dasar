package main

import "fmt"

func main() {
	var names [4]string

	names[0] = "Sultan"
	names[1] = "Salahuddin"
	names[2] = "Al-ayyubi"
	names[3] = "Syrkuh"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])
	fmt.Println(names[3])
	fmt.Println("-------------------------")

	// dari for loop
	for i := 0; i < 4; i++ {
		fmt.Println(names[i])
	}

	// array langsung
	var data = [5]int {
		45,
		23,
		67,
		23,
		94,
	}

	fmt.Println(data)

	// array lanjutan
	var values = [...]string {
		"rifqi",
		"rifaldi",
		"ahmad",
	}

	fmt.Println(values)
}