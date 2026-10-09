package main

import "fmt"

func main() {
	// Esta variable contiene la condición climática actual
	weather := "rainy"

	// TODO: Completa la sentencia if-else if-else para imprimir el mensaje apropiado
	if weather == "sunny" {
		fmt.Println("Wear sunscreen!")
	} else if weather == "rainy" {
		fmt.Println("Bring an umbrella!")
	} else if weather == "cold" {
		fmt.Println("Wear a jacket!")
	} else {
		fmt.Println("Check the forecast!")
	}
}
