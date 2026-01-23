package main

import "fmt"

func main() {
	persons := map[string]string{
		"name":  "Rifqi",
		"email": "rifqirifaldi94@gmail.com",
	}

	fmt.Println(persons["name"])
	fmt.Println(persons["email"])
	fmt.Println(persons)

	books := make(map[string]string)

	books["title"] = "Buku Pemrograman Golang"
	books["author"] = "Rifqi Rifaldi"
	books["ups"] = "Salah"

	fmt.Println(books)

	delete(books, "ups")
	fmt.Println(books)
}