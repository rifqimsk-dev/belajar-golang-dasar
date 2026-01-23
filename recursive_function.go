package main

import "fmt"

func loopFunction(value int) int {
	result := 1

	for i := value; i > 0; i-- {
		result *= i
	}

	return result
}

func recursiveFunction(value int) int {
	if value == 1 {
		return 1
	} else {
		return value * recursiveFunction(value-1)
	}
}

func main() {
	fmt.Println(loopFunction(10))
	fmt.Println(recursiveFunction(10))
}