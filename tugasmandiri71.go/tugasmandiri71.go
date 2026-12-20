package main

import "fmt"

func main() {
	var pilihan string
	var jenis string
	fmt.Scan(&pilihan)

	switch pilihan {
	case "A":
		jenis = "Mobil"
	case "B":
		jenis = "Motor"
	case "C":
		jenis = "Sepeda"
	case "D":
		jenis = "Bus"
	default:
		jenis = "Jenis kendaraan tidak tersedia"
	}

	fmt.Println(jenis)
}