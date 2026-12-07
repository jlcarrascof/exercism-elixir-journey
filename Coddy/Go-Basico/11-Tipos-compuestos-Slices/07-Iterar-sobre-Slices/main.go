package main

import "fmt"

func main() {
	// Un slice de frutas
	fruits := []string{"Apple", "Banana", "Cherry", "Dragon fruit", "Elderberry"}

	// TODO: Completa el bucle for usando range para recorrer el slice fruits
	// Imprime cada fruta con su posición así: "1. Apple"
	for index, fruit := range fruits {
		// Añade aquí tu código para imprimir cada fruta con su posición
		fmt.Printf("%d. %s\n", index+1, fruit)
	}
}
