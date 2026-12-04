package main

import "fmt"

func main() {
	// TODO: Crea un slice de cadenas de longitud 3 y capacidad 5 usando make
	// var names = ...
	names := make([]string, 3, 5)

	// Asigna valores al slice
	names[0] = "Alice"
	names[1] = "Bob"
	names[2] = "Charlie"

	// Imprime el slice
	fmt.Println("Names:", names)

	// Imprime la longitud y la capacidad del slice
	fmt.Printf("Length: %d, Capacity: %d\n", len(names), cap(names))
}
