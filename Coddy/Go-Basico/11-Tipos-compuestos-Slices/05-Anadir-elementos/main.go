package main

import "fmt"

func main() {
	// Un slice de frutas
	fruits := []string{"apple", "banana", "orange"}

	// TODO: Añade "grape" y "kiwi" al slice fruits
	// Escribe tu código aquí
	fruits = append(fruits, "grape", "kiwi")

	// Imprime el slice actualizado
	fmt.Println("My fruit collection:", fruits)
}
