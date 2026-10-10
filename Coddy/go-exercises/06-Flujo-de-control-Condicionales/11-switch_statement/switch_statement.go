package main

import "fmt"

func main() {
	// Esta variable representa un día de la semana
	day := "Saturday"
	
	// TODO: Completar la sentencia switch para verificar si el día es un día laborable o fin de semana
	switch day {
	case "Saturday", "Sunday":
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}
}
