package main

import "fmt"

func main() {
	var j, basis, pangkat int
	var hasil int

	fmt.Scan(&basis, &pangkat)

	hasil = 1
	for j = 1; j <= pangkat; j += 1 {
		hasil = hasil * basis
	}
	fmt.Println(hasil)
}