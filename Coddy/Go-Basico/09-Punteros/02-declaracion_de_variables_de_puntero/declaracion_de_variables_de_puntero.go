package main

import "fmt"

func main() {
	// Aquí hay una variable y un puntero hacia ella
	originalValue := 42
	pointerToValue := &originalValue

	// TODO: Declara una nueva variable de puntero llamada 'secondPointer'
	// que apunte a la misma dirección de memoria que 'pointerToValue'
	secondPointer := pointerToValue

	// No modifiques el código de abajo
	fmt.Printf("Original value: %v\n", originalValue)
	fmt.Printf("Value through first pointer: %v\n", *pointerToValue)
	fmt.Printf("Value through second pointer: %v\n", *secondPointer)

	// Cambiemos el valor original y veamos cómo todos los punteros reflejan el cambio
	originalValue = 100
	fmt.Printf("\nAfter changing original value to 100:\n")
	fmt.Printf("Original value: %v\n", originalValue)
	fmt.Printf("Value through first pointer: %v\n", *pointerToValue)
	fmt.Printf("Value through second pointer: %v\n", *secondPointer)
}
