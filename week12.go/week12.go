package main

import "fmt"

func main() {
	var minggu, total_minggu int
	var saldo_awal, kenaikan_tetap int
	var total_saldo, setoran_minggu_ini int

	fmt.Print("berapa minggu? ")
	fmt.Scan(&total_minggu)

	fmt.Print("saldo awalnya berapa? ")
	fmt.Scan(&saldo_awal)

	fmt.Print("kenaikan berapa? ")
	fmt.Scan(&kenaikan_tetap)

	total_saldo = saldo_awal
	setoran_minggu_ini = kenaikan_tetap

	for minggu = 1; minggu <= total_minggu; minggu++ {
		total_saldo = total_saldo + setoran_minggu_ini
		setoran_minggu_ini = setoran_minggu_ini + kenaikan_tetap
	}

	fmt.Println("total saldo =", total_saldo)
}
