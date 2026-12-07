package main

import "fmt"

func main() {
	// TODO: Crea un literal de slice llamado 'colors' que contenga las cadenas:
	// "red", "blue", "green", y "yellow"
	colors := []string{"red", "blue", "green", "yellow"}

	// Imprime el slice
	fmt.Println("Colors:", colors)

	// Imprime la longitud del slice
	fmt.Println("Number of colors:", len(colors))
}
