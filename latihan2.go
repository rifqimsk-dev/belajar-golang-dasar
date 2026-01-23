package main

import "fmt"

// 1. Masukkan PIN
// 2. Cek PIN, percobaan sampai 3x, jika lebih dari 3x maka ke blokir dan program keluar
// 3. Menampilkan pilihan : 1. Informasi Saldo 2. Tarik Tunai 3. Setor Tunai 4. Transfer

func main()  {
	var (
		pin int
		attempt int
	)

	saldo := 1000000
	pinSaya := 123456
	maxAttempt := 3

	for attempt < maxAttempt {
		fmt.Print("Masukkan PIN: ")
		fmt.Scan(&pin)

		if pin == pinSaya {
			break
		}

		attempt++
		sisaAttempt := maxAttempt - attempt
		fmt.Printf("PIN Salah, sisa percobaan %d kali lagi\n", sisaAttempt)
	}

	if attempt == maxAttempt {
		fmt.Print("PIN Anda Terblokir karena terlalu banyak percobaan")
		return
	}

	for {
		fmt.Println("+-----------------------+")
		fmt.Println("|  1. INFORMASI SALDO   |")
		fmt.Println("|  2. TRANSFER          |")
		fmt.Println("|  3. TARIK TUNAI       |")
		fmt.Println("|  4. SETOR TUNAI       |")
		fmt.Println("|  5. KELUAR            |")
		fmt.Println("+-----------------------+")
		fmt.Print("Masukkan Pilihan Anda: ")

		var pilihan int

		fmt.Scan(&pilihan)

		switch pilihan {
		case 1 :
			fmt.Println("+-------------------+")
			fmt.Println("|  INFORMASI SALDO  |")
			fmt.Println("+-------------------+")
			fmt.Println("Saldo anda: ", saldo)
		case 2 :
			fmt.Println("+------------+")
			fmt.Println("|  TRANSFER  |")
			fmt.Println("+------------+")
		case 3 :
			fmt.Println("+---------------+")
			fmt.Println("|  TARIK TUNAI  |")
			fmt.Println("+---------------+")
		case 4 :
			fmt.Println("+---------------+")
			fmt.Println("|  SETOR TUNAI  |")
			fmt.Println("+---------------+")
		case 5 :
			fmt.Println("+----------------+")
			fmt.Println("|  TERIMA KASIH  |")
			fmt.Println("+----------------+")
			return
		default :
			fmt.Println("Pilihan tidak tersedia")
			continue
		}
	}
}