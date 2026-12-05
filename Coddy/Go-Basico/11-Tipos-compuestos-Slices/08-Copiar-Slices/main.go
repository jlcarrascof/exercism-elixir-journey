package main

import "fmt"

func main() {
	// Slice de origen con nombres de frutas
	source := []string{"apple", "banana", "cherry", "date"}

	// Crea un slice de destino con capacidad para 3 elementos
	destination := make([]string, 3)

	// TODO: Usa la función copy para copiar elementos de source a destination
	copy(destination, source)

	// Imprime el slice de destino
	fmt.Println("Destination slice:", destination)
}
