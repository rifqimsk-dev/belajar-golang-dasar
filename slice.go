// tipe data slice adalah potongan dari array, yg membedakan ukuran slice bisa berubah
//  slice memiliki 3 data : pointer(penunjuk), length(panjang), capacity(kapasitas)

package main

import "fmt"

func main()  {
	data := [...]string {
		"Rifqi",
		"Rifaldi",
		"Aldi",
		"Romdoni",
		"Pangestu",
		"Joni",
		"Alex",
	}

	slice1 := data[:]
	fmt.Println(slice1)

	slice2 := data[2:5]
	fmt.Println(slice2)

	slice3 := data[:4]
	fmt.Println(slice3)

	slice4 := data[3:]
	fmt.Println(slice4)

	days := [...]string {"Senin","Selasa","Rabu","Kamis","Jumat","Sabtu","Minggu"}
	daySlice1 := days[2:]
	fmt.Println(daySlice1)

	daySlice1[0] = "Wednesday"
	daySlice1[1] = "Thursday"
	fmt.Println(daySlice1)

	// APPEND
	fmt.Println("---------------------------------")
	daySlice2 := append(daySlice1, "Liburan")
	daySlice2[0] = "Sabtu Lama"
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)

	// MAKE
	fmt.Println("---------------------------------")
	names := make([]string, 2,5)
	names[0] = "Rifal"
	names[1] = "Rifaldi"
	fmt.Println(names)

	name2 := append(names, "Suri")
	fmt.Println(name2)
	fmt.Println(len(names))
	fmt.Println(len(name2))
	fmt.Println(cap(names))
	fmt.Println(cap(name2))

	// COPY SLICE
	fmt.Println("---------------------------------")
	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice)

	fmt.Println(fromSlice)
	fmt.Println(toSlice)
}