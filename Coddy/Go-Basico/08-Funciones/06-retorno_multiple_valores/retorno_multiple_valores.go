package main

import "fmt"

// Esta función debe devolver tres valores: name, age e isStudent
func getPersonInfo() (string, int, bool) {
	// Las variables ya están definidas para ti
	name := "Alex"
	age := 25
	isStudent := true
	
	// TODO: Devuelve los tres valores (name, age, isStudent)
	return name, age, isStudent
}

func main() {
	// Llama a la función y almacena los valores devueltos
	name, age, isStudent := getPersonInfo()
	
	// Imprime los valores
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Is Student: %t\n", isStudent)
}
