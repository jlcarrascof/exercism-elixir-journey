package main

import "fmt"

func main() {
	// Recorre los números del 1 al 10
	for i := 1; i <= 10; i++ {
		// TODO: Usa la palabra clave continue para saltar los números que son divisibles por 3
		// Pista: Usa el operador módulo (%) para comprobar si i es divisible por 3
		
		if i % 3 == 0 {
			continue
		}
		
		fmt.Println(i)
	}
}
