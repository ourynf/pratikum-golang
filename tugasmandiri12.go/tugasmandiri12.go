package main

import "fmt"

func main() {
    var tinggi int
    const panjang = 4
    const lebar = 2
    fmt.Print("input tinggi: ")
    fmt.Scan(&tinggi)
    volume := panjang * lebar * tinggi
    berat := volume * 1000

    fmt.Println(volume)
    fmt.Println(berat)
}
