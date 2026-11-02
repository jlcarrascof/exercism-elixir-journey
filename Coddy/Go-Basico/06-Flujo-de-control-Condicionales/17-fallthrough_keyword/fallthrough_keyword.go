package main

import "fmt"

func main() {
	// Una variable que representa un día de la semana
	day := "Monday"
	
	// Sentencia switch para comprobar el día
	switch day {
	case "Monday":
		fmt.Println("It's a weekday!")
		// TODO: Añadir la palabra clave fallthrough aquí para continuar con el siguiente case
		fallthrough
	case "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("Time to work!")
	case "Saturday", "Sunday":
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("Invalid day!")
	}
}
