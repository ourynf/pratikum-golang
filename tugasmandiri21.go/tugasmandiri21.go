package main

import "fmt"

func main() {
	var totalKoin int
	fmt.Scan(&totalKoin)

	emas := totalKoin / 9
	sisaSetelahEmas := totalKoin % 9

	perak := sisaSetelahEmas / 3
	tembaga := sisaSetelahEmas % 3

	fmt.Printf("%d %d %d\n", emas, perak, tembaga)
}