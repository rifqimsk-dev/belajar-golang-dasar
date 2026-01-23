package main

import "fmt"

func getHello(name string) string {
	hello := "Hai nama saya " + name
	return hello
}

func main() {
	result := getHello("Rifaldi")
	fmt.Println(result)
}