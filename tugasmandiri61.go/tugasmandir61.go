
package main

import "fmt"

func main() {
    var peserta, motor int

    fmt.Print("Masukkan jumlah peserta: ")
    fmt.Scan(&peserta)

    if peserta%2 == 0 {
        motor = peserta / 2
    } else {
        motor = (peserta / 2) + 1
    }

    fmt.Println("Jumlah motor yang diperlukan:", motor)
}
