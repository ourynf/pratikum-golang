package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64
	fmt.Scan(&x)

	batas := int(math.Ceil(x)) * 10
	n := int(math.Round(x * 10))

	selesai := false
	for !selesai {
		n++
		fmt.Println(float64(n) / 10)
		selesai = n >= batas
	}
}