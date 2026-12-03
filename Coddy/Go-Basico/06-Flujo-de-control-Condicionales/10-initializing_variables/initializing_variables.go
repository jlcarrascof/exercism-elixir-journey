package main

import "fmt"

func main() {
    var quantity int
    fmt.Scan(&quantity)

    // TODO: declara itemName con var y un tipo string explícito, asígnalo a "Widget"
    var itemName string = "Widget"

    // TODO: declara reserved con var y un tipo bool explícito; déjalo sin asignar (valor cero)
    var reserved bool

    // TODO: declara available con := como quantity > 0
    available := quantity > 0

    fmt.Println("Item:", itemName)
    fmt.Println("Quantity:", quantity)
    fmt.Println("Reserved:", reserved)
    fmt.Println("Available:", available)
}
