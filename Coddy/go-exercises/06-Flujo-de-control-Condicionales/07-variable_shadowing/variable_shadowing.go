package main

import "fmt"

func main() {
	// Variable de ámbito externo
	message := "Hello from outer scope"
	
	isLoggedIn := true
	
	if isLoggedIn {
		// TODO: Crear una nueva variable llamada 'message' con el valor "Hello from inner scope"
		message := "Hello from inner scope"
		
		// Esto imprime el mensaje del ámbito interno
		fmt.Println(message)
	}
	
	// Esto imprime el mensaje del ámbito externo
	fmt.Println(message)
}
