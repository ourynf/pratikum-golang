package main

import "fmt"

func main() {
	var n, j, jumlah int

	fmt.Scan(&n)

	jumlah = 0
	for j = 1; j <= n; j += 1 {
		jumlah = jumlah + j
	}
	fmt.Println(jumlah)
}