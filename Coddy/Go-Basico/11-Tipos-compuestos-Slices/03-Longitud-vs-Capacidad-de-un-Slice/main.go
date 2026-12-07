package main

import "fmt"

func main() {
	// Un slice con 3 elementos pero capacidad de 5
	numbers := make([]int, 3, 5)

	// TODO: Imprimir la longitud del slice usando len()
	fmt.Println("Length:", len(numbers))

	// TODO: Imprimir la capacidad del slice usando cap()
	fmt.Println("Capacity:", cap(numbers))
}
