package main

import "fmt"

func main() {
	var (
		namaBarang 		string
		hargaBarang 	float64
		totalHarga 		float64
		uangBayar 		float64
		pin 			int
		attempt			int
	)

	fmt.Println("===================================================")
	fmt.Println("PROGRAM KASIR SEDERHANA")
	fmt.Println("===================================================")

	pinSaya	:= 123456
	maxAttempt := 3

	for attempt < maxAttempt {
		fmt.Print("Masukkan PIN: ")
		fmt.Scan(&pin)
		
		if pin == pinSaya {
			break
		}

		attempt++
		fmt.Printf("PIN Salah, percobaan %d / %d\n", attempt, maxAttempt)
	}

	if attempt == maxAttempt {
		fmt.Print("Terlalu banyak percobaan, PIN diblokir!")
		return
	}

	for {
		fmt.Print("Masukkan nama barang: ")
		fmt.Scan(&namaBarang)

		if namaBarang == "selesai" {
			break
		}

		fmt.Print("Masukkan harga barang: ")
		fmt.Scan(&hargaBarang)

		totalHarga += hargaBarang
	}

	fmt.Println("===================================================")
	fmt.Println("Total belanja: ",totalHarga)

	for uangBayar < totalHarga {
		fmt.Println("Uang kamu kurang")
		fmt.Print("Masukkan jumlah uang: ")
		fmt.Scan(&uangBayar)
	}

	kembalian := uangBayar - totalHarga

	fmt.Println("===================================================")
	fmt.Println("Total harga: ", totalHarga)
	fmt.Println("Jumlah uang: ", uangBayar)
	fmt.Println("Kembalian: ", kembalian)
	fmt.Println("Terima kasih...")
}