package main

import "fmt"

func main() {
	// Estas variables ya están definidas para ti
	age := 25
	height := 5.9
	isStudent := true
	name := "Alex"

	// TODO: Usa fmt.Printf para imprimir la siguiente oración con los verbos de formato correctos:
	// "Name: Alex, Age: 25, Height: 5.900000, Student: true"

	// Escribe tu código debajo:
	fmt.Printf("Name: %s, Age: %d, Height: %f, Student: %t\n", name, age, height, isStudent)
}
