package main

import "fmt"

func main() {
	var berat, total, perjalanan int
	var status string

	total = 0
	perjalanan = 0
	for total < 50 && perjalanan < 3 {
		fmt.Scan(&berat)
		total = total + berat
		perjalanan = perjalanan + 1
	}

	if total >= 50 {
		status = "Target Tercapai"
	} else {
		status = "Target Belum Tercapai"
	}
	fmt.Println(perjalanan, total, status)
}