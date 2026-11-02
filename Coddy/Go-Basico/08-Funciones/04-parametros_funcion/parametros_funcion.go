package main

import "fmt"

// TODO: Agrega parámetros a esta función para aceptar un saludo y un nombre
// La función debe recibir dos parámetros de tipo string: greeting y name
// Puedes escribirlos como (greeting string, name string) o (greeting, name string)
func createGreeting(greeting string, name string) string {
	// TODO: Devuelve una cadena que combine el saludo y el nombre
	// Por ejemplo: "Hello, John!"
	// Usa el formato: greeting + ", " + name + "!"
	return greeting + ", " + name + "!"
}

func main() {
	// Estas llamadas de prueba ya están definidas para ti
	message := createGreeting("Hello", "Gopher")
	fmt.Println(message)
	
	// Prueba con diferentes valores
	message = createGreeting("Welcome", "Friend")
	fmt.Println(message)
}
