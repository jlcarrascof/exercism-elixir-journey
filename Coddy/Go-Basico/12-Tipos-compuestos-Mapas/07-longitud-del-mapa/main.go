package main

import "fmt"

func main() {
	// Un mapa de países y sus capitales
	countries := map[string]string{
		"France": "Paris",
		"Japan":  "Tokyo",
		"Brazil": "Brasília",
		"Canada": "Ottawa",
		"Egypt":  "Cairo",
	}

	// TODO: Usa la función len() para obtener el número de países en el mapa
	// y almacénalo en una variable llamada countryCount
	countryCount := len(countries)

	// Imprimir el número de países
	fmt.Printf("The map contains %d countries\n", countryCount)
}
