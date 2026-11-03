package main

import "fmt"

func main() {
	// Aquí está nuestra variable string
	message := "Hello, pointers!"

	// Este es un puntero a nuestra variable message
	messagePtr := &message

	// TODO: Desreferencia el messagePtr para obtener el valor al que apunta
	// y guárdalo en la variable 'value'
	value := *messagePtr

	// Imprime los resultados
	fmt.Println("The pointer points to the value:", value)
}
