package main

import "fmt"

func main() {
	// Deklarasi variabel
	var kode, jumlah int     // kode genre dan jumlah tiket (masukan)
	var genre string         // nama genre (keluaran)
	var harga, total int     // harga per tiket dan total pembayaran

	// Membaca dua bilangan bulat: kode genre, lalu jumlah tiket
	fmt.Scan(&kode, &jumlah)

	// switch berdasarkan NILAI (kode) untuk menentukan genre dan harga
	switch kode {
	case 1:
		genre = "Action"
		harga = 50000
	case 2:
		genre = "Comedy"
		harga = 40000
	default:
		// Jika kode selain 1 dan 2, program berhenti
		fmt.Println("Kode tidak valid")
		return
	}

	// Menghitung total pembayaran = harga per tiket x jumlah tiket
	total = harga * jumlah

	// switch tanpa ekspresi (berisi KONDISI) untuk format titik ribuan
	switch {
	case total >= 1000000:
		// Contoh: 1200000 dicetak sebagai Rp1.200.000
		fmt.Printf("%s, Rp%d.%03d.000, %d\n", genre, total/1000000, (total%1000000)/1000, jumlah)
	default:
		// Contoh: 120000 dicetak sebagai Rp120.000
		fmt.Printf("%s, Rp%d.000, %d\n", genre, total/1000, jumlah)
	}
}