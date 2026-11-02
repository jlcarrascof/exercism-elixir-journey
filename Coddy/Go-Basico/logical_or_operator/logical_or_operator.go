package main

import "fmt"

func main() {
	// Estas variables rastrean si las tareas están completas
	homeworkComplete := false
	extraCreditComplete := true
	
	// TODO: Use the logical OR operator (||) to determine if the student passes
	// A student passes if either homework OR extra credit is complete
	// Reemplaza el valor de marcador de posición de abajo con esa expresión
	passesClass := homeworkComplete || extraCreditComplete
	
	// Muestra el resultado
	fmt.Println("Homework complete:", homeworkComplete)
	fmt.Println("Extra credit complete:", extraCreditComplete)
	fmt.Println("Student passes class:", passesClass)
}
