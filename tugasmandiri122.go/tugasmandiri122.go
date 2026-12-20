package main

import "fmt"

func main() {
	var status string
	var durasi, jumlah, total int

	jumlah = 0
	total = 0
	fmt.Scan(&status, &durasi)
	for status == "Storm" {
		jumlah = jumlah + 1
		total = total + durasi
		fmt.Scan(&status, &durasi)
	}

	fmt.Println("Total Storm =", jumlah)
	fmt.Println("Total Duration =", total, "minutes")
}