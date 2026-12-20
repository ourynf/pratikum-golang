package main

import "fmt"

func main() {
	var gp int
	var jamLembur int
	fmt.Scan(&gp, &jamLembur)

	bl := jamLembur * 45000
	pt := int(0.02*float64(gp) + 0.035*float64(gp))
	gb := gp + bl - pt

	fmt.Println(gb)
}