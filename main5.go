package main

import "fmt"

func main() {
	const nama = "Rara"
	const tinggi = 156
	const umur int = 19
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
	fmt.Println("nama:", nama)
	fmt.Println("tinggi :", tinggi)
	fmt.Println("umur:", umur)
	fmt.Println(A, B, C)
}
