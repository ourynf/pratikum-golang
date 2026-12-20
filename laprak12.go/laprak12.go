package main

import "fmt"

func main() {
    var nim, nama, kelas string

    fmt.Print("Masukan NIM: ")
    fmt.Scan(&nim)
    fmt.Print("Masukan Nama:")
    fmt.Scan(&nama)
    fmt.Print("Masukan Kelas:")
    fmt.Scan(&kelas)

    fmt.Println("perkenalkan nama saya", nama, "salah satu mahasiswa kelas", kelas, "dengan nim", nim)
}
