package main

import "fmt"

func main() {
	// TODO: Crea un mapa literal llamado 'capitals' que asocie países con sus ciudades capitales
	// Incluye al menos estos tres pares:
	// "France" -> "Paris"
	// "Japan" -> "Tokyo"
	// "Brazil" -> "Brasilia"
	capitals := map[string]string{
		"France": "Paris",
		"Japan":  "Tokyo",
		"Brazil": "Brasilia",
	}

	// Esto imprimirá el mapa
	fmt.Println(capitals)

	// Esto imprimirá la capital de Japón
	fmt.Println("The capital of Japan is:", capitals["Japan"])
}
