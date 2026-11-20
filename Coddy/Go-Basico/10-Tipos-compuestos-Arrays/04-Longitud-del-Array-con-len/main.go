package main

import "fmt"

func main() {
	// Este es nuestro arreglo de frutas favoritas
	favoriteFruits := [5]string{"Apple", "Banana", "Orange", "Mango", "Strawberry"}
	
	// Usa la función len() para obtener la longitud del arreglo favoriteFruits
	// y guárdala en la variable numberOfFruits
	var numberOfFruits int
	numberOfFruits = len(favoriteFruits)
	
	// Esto imprimirá el número de frutas en el arreglo
	fmt.Printf("There are %d fruits in the array\n", numberOfFruits)
}
