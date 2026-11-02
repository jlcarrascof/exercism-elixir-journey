package main

import "fmt"

func main() {
	// Recorre los números del 1 al 10
	for i := 1; i <= 10; i++ {
		fmt.Printf("Checking number: %d\n", i)

		// TODO: Comprueba si el número actual es divisible por 3
		// Si lo es, imprime "Found it: [number]!" y usa break para salir del bucle

		if i % 3 == 0 {
			fmt.Printf("Found it: %d!\n", i)
			break
		}
	}

	fmt.Println("Search complete")
}
