package main

import "fmt"

func getGoodBy(name string) string {
	return "Hai " + name
}

func main() {
	hai := getGoodBy
	call := getGoodBy
	
	fmt.Println(hai("rifal"))
	fmt.Println(hai("rifqi"))
}