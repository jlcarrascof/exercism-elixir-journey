package main

import "fmt"

func main() {
	// El nombre del día ya está definido
	dayName := "Wednesday"
	
	// Variable para almacenar la descripción
	var description string
	
	// TODO: Escribe una sentencia switch que establezca la descripción basándose en dayName
	// Para Monday: "Start of the week"
	// Para Wednesday: "Midweek"
	// Para Friday: "Almost weekend"
	// Para Saturday o Sunday: "Weekend"
	// Para cualquier otro día: "Regular day"
	switch dayName {
	case "Monday":
		description = "Start of the week"
	case "Wednesday":
		description = "Midweek"
	case "Friday":
		description = "Almost weekend"
	case "Saturday", "Sunday":
		description = "Weekend"
	default:
		description = "Regular day"
	}
	
	// Imprime el resultado
	fmt.Printf("%s is %s\n", dayName, description)
}
