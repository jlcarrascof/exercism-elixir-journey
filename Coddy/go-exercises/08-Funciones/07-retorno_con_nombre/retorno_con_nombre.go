package main

import "fmt"

// Esta función utiliza valores de retorno con nombre
func getPersonInfo() (name string, age int, isStudent bool) {
	// TODO: Asignar valores a las variables de retorno con nombre
	// name debe ser "Alex"
	// age debe ser 25
	// isStudent debe ser true

	// La sentencia "return" sin argumentos devolverá los valores de retorno con nombre
	name = "Alex"
	age = 25
	isStudent = true
	return
}

func main() {
	name, age, isStudent := getPersonInfo()
	fmt.Printf("Name: %s\nAge: %d\nStudent: %t\n", name, age, isStudent)
}
