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
	a := readInt()
	b := readInt()

	// Elimina cada asignación en blanco cuando tu solución use esa entrada.

	// TODO: Compara a con b e imprime LESS, EQUAL o GREATER.
	if a < b {
		fmt.Println("LESS")
	} else if a == b {
		fmt.Println("EQUAL")
	} else {
		fmt.Println("GREATER")
	}
}
