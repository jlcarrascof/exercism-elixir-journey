package main

import "fmt"

func main() {
    // Información del artículo
    itemName := "Bluetooth Speaker"
    itemID := 4521
    totalPrice := 136.5
    quantity := 3
    discountRate := 0.20
    grade := 'B'
    inStock := true

    // TODO: Usa fmt.Printf() para imprimir exactamente:
    // Item: Bluetooth Speaker (ID: 4521)
    // Quantity: 3, Total: $136.50
    // Discount: 20.0%
    // Grade: B, In Stock: true
    //
    // Pista: usa %s, %d, %.2f, %.1f, %c, %t y %% donde cada uno sea necesario
    fmt.Printf("Item: %s (ID: %d)\n", itemName, itemID)
    fmt.Printf("Quantity: %d, Total: $%.2f\n", quantity, totalPrice)
    fmt.Printf("Discount: %.1f%%\n", discountRate * 100)
    fmt.Printf("Grade: %c, In Stock: %t\n", grade, inStock)
}
