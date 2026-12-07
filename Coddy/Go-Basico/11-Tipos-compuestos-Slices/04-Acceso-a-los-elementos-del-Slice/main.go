package main

import "fmt"

func main() {
	// Una rebanada (slice) de frutas
	fruits := []string{"apple", "banana", "cherry", "date", "elderberry"}

	// TODO: Acceder a la primera fruta (índice 0) y almacenarla en una variable llamada firstFruit
	firstFruit := fruits[0]

	// TODO: Acceder a la tercera fruta (índice 2) y almacenarla en una variable llamada thirdFruit
	thirdFruit := fruits[2]

	// Imprimir los resultados
	fmt.Println("The first fruit is:", firstFruit)
	fmt.Println("The third fruit is:", thirdFruit)
}
