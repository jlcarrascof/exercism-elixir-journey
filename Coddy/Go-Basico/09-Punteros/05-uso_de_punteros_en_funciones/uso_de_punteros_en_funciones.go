package main

import (
	"fmt"
	"strings"
)

// makeUppercase toma un puntero a una cadena y cambia la cadena a mayúsculas
func makeUppercase(strPtr *string) {
	// TODO: Usa strings.ToUpper() para cambiar la cadena a la que apunta strPtr
	// Pista: Necesitas desreferenciar el puntero para acceder al valor de la cadena
	*strPtr = strings.ToUpper(*strPtr)

}

func main() {
	// Ya tenemos una variable de cadena
	message := "hello, world"

	// Imprimir el mensaje original
	fmt.Printf("Original message: %s\n", message)

	// Llamar a makeUppercase con la dirección de message
	makeUppercase(&message)

	// Imprimir el mensaje modificado
	fmt.Printf("Modified message: %s\n", message)
}
