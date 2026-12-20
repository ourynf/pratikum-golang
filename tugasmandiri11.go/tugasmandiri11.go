package main

import "fmt"

func main() {
    var r float64
    fmt.Print("input r: ")
    fmt.Scan(&r)
    keliling := 2.0 * (22.0 / 7.0) * r
    jarak := 10.0 * keliling

    fmt.Println(keliling)
    fmt.Println(jarak)
}

