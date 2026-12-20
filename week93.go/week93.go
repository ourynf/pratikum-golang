package main
import "fmt"

func main() {
	var angka int
	fmt.Print("input angka : ")
	fmt.Scan(&angka)

	if angka%2 == 0 && angka < 0 {
		fmt.Print(true)
	} else {
		fmt.Print(false)
	}

}
