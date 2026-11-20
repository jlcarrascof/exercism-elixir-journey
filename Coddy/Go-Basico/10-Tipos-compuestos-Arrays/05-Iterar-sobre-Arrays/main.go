package main

import "fmt"

func main() {
	// Array de frutas
	fruits := [5]string{"Apple", "Banana", "Orange", "Grape", "Mango"}
	
	// Completa el bucle for para imprimir cada fruta del array
	for i := 0; i < len(fruits); i++ {
		fmt.Println(fruits[i])
	}
}
