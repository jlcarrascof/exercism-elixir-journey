package main

import "fmt"

func main() {
	// Esta es nuestra variable de ejemplo
	name := "Gopher"

	// Esto declara una variable puntero para almacenar la dirección de una cadena
	var namePointer *string

	// TODO: Usa el operador de dirección (&) para obtener la dirección de memoria de 'name'
	// y guárdala en la variable 'namePointer'
	namePointer = &name

	// Imprime el valor al que apunta el puntero
	fmt.Printf("The value at that memory address is: %v\n", *namePointer)
}
