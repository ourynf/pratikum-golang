package main

import "fmt"

func main() {
	var bilangan int
	fmt.Scan(&bilangan)

	if bilangan > 0 {
		fmt.Print("positif")
	} else {
		fmt.Print("negatif")
	}
}
