package main

import "fmt"

type Alamat struct {
	Kota  string
	Jalan string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

func main() {
	mhs := Mahasiswa{
		Nama: "Rara",
		Umur: 19,
		Alamat: Alamat{
			Kota:  "Mamuju",
			Jalan: "Jl.poros",
		},
	}

	fmt.Println(mhs.Alamat.Kota) // Output: Mamuju
}
