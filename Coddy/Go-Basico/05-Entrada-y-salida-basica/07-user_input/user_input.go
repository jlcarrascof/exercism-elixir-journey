package main

import "fmt"

func main() {
	// Declara una variable para almacenar el nombre del usuario
	var name string

	// Muestra un aviso para el usuario
	fmt.Print("Enter your name: ")

	// TODO: Usa fmt.Scanln() para leer la entrada del usuario en la variable 'name'
	fmt.Scanln(&name)

	// Muestra un saludo usando el nombre ingresado
	fmt.Printf("Hello, %s! Nice to meet you.", name)
}
