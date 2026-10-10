package main

import "fmt"

func main() {
	// Esto representa la hora actual en formato de 24 horas (0-23)
	timeOfDay := 14 // Esto es 2:00 PM
	
	// TODO: Completa la sentencia switch sin una expresión
	// para imprimir el saludo apropiado según la hora del día
	switch {
	case timeOfDay >= 5 && timeOfDay <= 11:
		fmt.Println("Good morning!")
	case timeOfDay >= 12 && timeOfDay <= 17:
		fmt.Println("Good afternoon!")
	case timeOfDay >= 18 && timeOfDay <= 21:
		fmt.Println("Good evening!")
	default:
		fmt.Println("Hello!")
	}
}
