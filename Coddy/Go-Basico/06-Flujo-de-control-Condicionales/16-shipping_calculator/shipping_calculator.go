package main

import "fmt"

func main() {
    var weight int
    fmt.Scan(&weight)

    // TODO: completa la sentencia switch sin una expresión:
    // weight <= 0: print "Invalid weight"
    // weight <= 1: print "Cost: $5"
    // weight <= 5: print "Cost: $10"
    // weight <= 20: print "Cost: $20"
    // anything else: print "Cost: $50"
    switch {
    case weight <= 0:
        fmt.Println("Invalid weight")
    case weight <= 1:
        fmt.Println("Cost: $5")
    case weight <= 5:
        fmt.Println("Cost: $10")
    case weight <= 20:
        fmt.Println("Cost: $20")
    default:
        fmt.Println("Cost: $50")
    }
}
