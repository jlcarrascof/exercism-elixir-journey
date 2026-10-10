package main

import "fmt"

func main() {
    var reading int
    fmt.Scan(&reading)

    switch temp := reading; {
    case temp >= 100:
        // TODO: imprime "Boiling"
        fmt.Println("Boiling")
    case temp >= 30:
        // TODO: imprime "Hot"
        fmt.Println("Hot")
    case temp >= 15:
        // TODO: imprime "Mild"
        fmt.Println("Mild")
    case temp >= 1:
        // TODO: imprime "Cold"
        fmt.Println("Cold")
    default:
        // TODO: imprime "Freezing"
        fmt.Println("Freezing")
    }
}
