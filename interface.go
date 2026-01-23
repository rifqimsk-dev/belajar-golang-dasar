package main

import "fmt"

type HasName interface {
	GetName() any
}

func SayHello(value HasName) {
	fmt.Println("Hello", value.GetName())
}

type Animal struct {
	Name string
}

type Person struct {
	Name string
}

func (animal Animal) GetName() any {
	return animal.Name
}

func (person Person) GetName() any {
	return person.Name
}

func main() {
	animal := Animal {
		Name: "Meong",
	}

	person := Person {
		Name: "Udin",
	}

	SayHello(animal)
	SayHello(person)
}