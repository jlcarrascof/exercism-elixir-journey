package main

import (
	"bufio"
	"os"
	"strconv"
	"fmt" // Descomenta este import para usar fmt.Println.
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine() string {
	scanner.Scan()
	return scanner.Text()
}

func readInt() int {
	n, _ := strconv.Atoi(readLine())
	return n
}

func main() {
	name := readLine()
	quantity := readInt()

	// Elimina cada asignación en blanco cuando tu solución use esa entrada.

	// TODO: Imprime el nombre del ítem y la cantidad en sus líneas etiquetadas.
	fmt.Println("Item:", name)
	fmt.Println("Quantity:", quantity)
}
