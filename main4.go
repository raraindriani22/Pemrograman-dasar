package main

import "fmt"

func main() {
	var variabel = "belajar golang 4"
	fmt.Println("variabel:", variabel)
	//mendeklarasikan variabel denagn var
	var status bool
	fmt.Println(status)
	//dengan type interface/tanpa tipe data
	var kota = "mamuju"
	fmt.Println("kota", kota)
	//dengan short declaration ( menggunakan :=)
	judul := "belajar golang"
	nilai := 95
	fmt.Println("judul:", judul)
	fmt.Println("nilai:", nilai)

	//mendeklarasikan beberapa variabel
	a, b, c := "nama", "Rara", "19"
	fmt.Println(a, b, c)
	//mengganti nilai variabel
	var jumlah int = 10
	jumlah = 15
	fmt.Println(jumlah)
}
