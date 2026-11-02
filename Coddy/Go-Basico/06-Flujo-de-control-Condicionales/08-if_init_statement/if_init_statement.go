package main

import "fmt"

func main() {
    var price int
    fmt.Scan(&price)

    discount := 5

    // TODO: usando la forma if init-statement, declara un 'discount' sombreado como price / 10,
    // luego comprueba si ese discount sombreado es mayor que 20; tanto en el if como en el else
    // blocks, print "Order discount:" followed by the shadowed discount
    if discount := price / 10; discount > 20 {
        fmt.Println("Order discount:", discount)
    } else {
        fmt.Println("Order discount:", discount)
    }

    fmt.Println("Default discount:", discount)
}
