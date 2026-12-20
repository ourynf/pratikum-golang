 package main

import "fmt"

func main() {
    var fahrenheit int
    var celcius int
    fmt.Print("masukan suhu fahrenheit: ")
    fmt.Scanln(&fahrenheit)

    celcius = (fahrenheit - 32) * 5 / 9
    fmt.Println("=================================")
    fmt.Println("suhu dalam fahrenheit adalah", fahrenheit, "derajat")
    fmt.Println("suhu dalam celcius adalah", celcius, "derajat")
}
