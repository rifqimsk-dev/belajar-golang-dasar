package main

import "fmt"

type Biodata struct {
	NIK    int
	Name   string
	Age    int
	Status string
}

func (biodata Biodata) sayHello(name string) {
	fmt.Println("Hai", name, "nama saya", biodata.Name)
}

func main() {
	var rifal Biodata

	rifal.NIK = 36012323897
	rifal.Name = "Rifal"
	rifal.Age = 26
	rifal.Status = "Single"

	fmt.Println(rifal)
	fmt.Println(rifal.NIK)

	neymar := Biodata {
		NIK: 358947957,
		Name: "Neymar Jr",
		Age: 30,
		Status: "Double",
	}

	fmt.Println(neymar)

	andi := Biodata {
		34893499,
		"Andi",
		28,
		"Double",
	}

	fmt.Println(andi)

	neymar.sayHello("ucok")
}