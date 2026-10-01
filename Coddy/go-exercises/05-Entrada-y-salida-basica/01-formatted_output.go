package main

import "fmt"

func main() {
	// Información del producto
	productName := "Wireless Headphones"
	productPrice := 79.99
	productInStock := true
	productID := 12345

    // TODO: Usa fmt.Printf() con verbos de formato para mostrar la información del producto:
    // Product: Wireless Headphones (ID: 12345)
    // Price: $79.99
    // In Stock: true
    //
    // Pista: Usa %s para cadenas, %d para enteros, %.2f para flotantes, %t para booleanos
    // Recuerda añadir \n al final de cada línea para un formato adecuado
    fmt.Printf("Product: %s (ID: %d)\n", productName, productID)
    fmt.Printf("Price: $%.2f\n", productPrice)
    fmt.Printf("In Stock: %t\n", productInStock)
}
