package main

import "fmt"

func main() {
	// Aquí está nuestro slice original de frutas
	fruits := []string{"apple", "banana", "orange", "grape", "kiwi"}

	// TODO: Crea un nuevo slice llamado 'firstThree' que contenga solo las tres primeras frutas
	firstThree := fruits[:3]

	// TODO: Crea un nuevo slice llamado 'lastTwo' que contenga solo las dos últimas frutas
	lastTwo := fruits[3:]

	// Imprime los resultados
	fmt.Println("First three fruits:", firstThree)
	fmt.Println("Last two fruits:", lastTwo)
}
