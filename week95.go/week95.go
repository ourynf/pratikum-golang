package main

import "fmt"

func main () {
	var nilai int
	fmt.Print("input nilai : ")
	fmt.Scan(&nilai)

	if nilai > 100 || nilai < 0 { //kalau nilai lebih dari 100 ATAU kurang dari 0
		fmt.Print("nilai tidak valid")
	} else if nilai >= 80 && nilai <= 100 {
		fmt.Print("A") //nilai 80-100 hasil A
	} else if nilai >= 70 && nilai < 80 {
		fmt.Print("B")
	} else if nilai >= 60 && nilai < 70 {
		fmt.Print("C")
	} else if nilai >= 50 && nilai < 60 {
		fmt.Print("D")
	} else {
		fmt.Print("E")
	}
}