package main

import "fmt"

func main() {
	// Estas variables ya están configuradas para ti
	keepRunning := true
	count := 0
	
	// TODO: Completa el bucle for que utiliza solo una condición (como un bucle while)
	// El bucle debe continuar mientras keepRunning sea true
	for keepRunning {
		// Imprimir el conteo actual
		fmt.Println(count)
		
		// Incrementar count
		count++
		
		// Verificar si count es 5, y si es así, establecer keepRunning en false
		if count >= 5 {
			keepRunning = false
		}
	}
}
