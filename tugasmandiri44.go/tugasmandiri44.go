package main

import "fmt"

func main() {
	var n, j int
	var hasil int

	fmt.Scan(&n)

	hasil = 1
	for j = 1; j <= n; j += 1 {
		hasil = hasil * j
	}
	fmt.Println(hasil)
}