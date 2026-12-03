package main

import "fmt"

func main() {
    var savings int
    var dailyAmount int
    fmt.Scan(&savings)
    fmt.Scan(&dailyAmount)

    days := 0

    // TODO: usa un bucle for con solo una condición (sin init ni post statement)
    // que añade dailyAmount a savings e incrementa days, hasta que savings
    // alcance al menos 1000
    for savings < 1000 {
        savings += dailyAmount
        days++
    }

    fmt.Println("Days needed:", days)
    fmt.Println("Final savings:", savings)
}
