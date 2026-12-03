package main

import "fmt"

func main() {
	// Este es un puntero nil a un entero
	var ptr *int

	// TODO: Verificar si ptr es nil
	// Si es nil, imprimir "The pointer is nil"
	// Si no es nil, imprimir "The pointer is not nil"
	if ptr == nil {
		fmt.Println("The pointer is nil")
	} else {
		fmt.Println("The pointer is not nil")
	}

	fmt.Println("Program completed")
}
