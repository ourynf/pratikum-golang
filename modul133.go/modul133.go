
package main

import "fmt"

func main() {
    var target, donasi, total, jumlah int

    fmt.Scan(&target)

    total = 0
    jumlah = 0

    for {
        fmt.Scan(&donasi)

        total += donasi
        jumlah++

        fmt.Printf("Donatur %d: Menyumbang %d. Total terkumpul: %d\n",
            jumlah, donasi, total)

        if total >= target {
            break
        }
    }

    fmt.Printf("Target tercapai! Total donasi: %d dari %d donatur.\n",
        total, jumlah)
}
