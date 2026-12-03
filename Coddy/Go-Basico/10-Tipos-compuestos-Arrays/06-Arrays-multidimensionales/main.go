package main

import "fmt"

func main() {
	// Esta es una cuadrícula de 3x3 representada como una matriz bidimensional
	grid := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	
	// Acceder e imprimir el valor en la fila 1, columna 2 (debería ser 6)
	// Los índices de la matriz comienzan en 0, por lo que la fila 1 es la segunda fila
	value := grid[1][2]
	fmt.Println(value)
}
