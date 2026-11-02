package main

import "fmt"

func main() {
	// Estas variables ya están definidas para ti
	age := 25
	price := 19.99
	isAvailable := true
	productName := "Wireless Headphones"

	// TODO: Usa fmt.Printf con %T para imprimir el tipo de la variable 'age'
	// La salida debe ser: "The type of age is: int"
	fmt.Printf("The type of age is: %T\n", age)

	// TODO: Usa fmt.Printf con %T para imprimir el tipo de la variable 'price'
	// La salida debe ser: "The type of price is: float64"
	fmt.Printf("The type of price is: %T\n", price)

	// TODO: Usa fmt.Printf con %T para imprimir el tipo de la variable 'isAvailable'
	// La salida debe ser: "The type of isAvailable is: bool"
	fmt.Printf("The type of isAvailable is: %T\n", isAvailable)

	// TODO: Usa fmt.Printf con %T para imprimir el tipo de la variable 'productName'
	// La salida debe ser: "The type of productName is: string"
	fmt.Printf("The type of productName is: %T\n", productName)
}
