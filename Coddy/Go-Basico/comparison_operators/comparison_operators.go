package main

import "fmt"

func main() {
	// Variables predefinidas para comparar
	num1 := 10
	num2 := 10
	name1 := "Go"
	name2 := "Python"

	// TODO: Compara num1 y num2 usando el operador == (igualdad)
	// y guarda el resultado en numbersEqual
	numbersEqual := num1 == num2

	// TODO: Compara name1 y name2 usando el operador != (desigualdad)
	// y guarda el resultado en namesNotEqual
	namesNotEqual := name1 != name2

	// Imprimir los resultados
	fmt.Println("Are the numbers equal?", numbersEqual)
	fmt.Println("Are the names different?", namesNotEqual)
}
