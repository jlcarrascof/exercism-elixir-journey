package main

import "fmt"

func main() {
	// Número de filas y columnas de nuestra cuadrícula
	rows := 3
	columns := 3
	
	// TODO: Crea un bucle anidado para imprimir una cuadrícula de asteriscos (*)
	// El bucle externo debe recorrer las filas
	// El bucle interno debe recorrer las columnas
	for i := 0; i < rows; i++ {
		// Añade aquí el bucle interno para imprimir asteriscos en cada columna
		
		for j := 0; j < columns; j++ {
			fmt.Print("* ")
		}
		
		// Esto imprime un salto de línea después de cada fila
		fmt.Println()
	}
}
