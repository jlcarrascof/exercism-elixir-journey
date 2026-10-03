package main

import "fmt"

func main() {
	quantity := 12
	price := 4.5
	label := "Box"

	inStock := quantity > 0
	fullLabel := label + "es"
	average := price / 2

	// TODO: imprime, uno por línea:
	// "The type of inStock is: bool"
	// "The type of fullLabel is: string"
	// "The type of average is: float64"
	fmt.Printf("The type of inStock is: %T\n", inStock)
	fmt.Printf("The type of fullLabel is: %T\n", fullLabel)
	fmt.Printf("The type of average is: %T\n", average)
}
