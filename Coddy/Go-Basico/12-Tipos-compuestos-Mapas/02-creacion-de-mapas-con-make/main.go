package main

import "fmt"

func main() {
	// TODO: Crea un mapa llamado 'favoriteColors' usando make
	// Las claves deben ser cadenas de texto (nombres) y los valores también deben ser cadenas de texto (colores)
	favoriteColors := make(map[string]string)

	// Agrega algunos pares clave-valor al mapa
	favoriteColors["Alice"] = "Blue"
	favoriteColors["Bob"] = "Green"
	favoriteColors["Charlie"] = "Red"

	// Imprime el mapa
	fmt.Println("Favorite colors:", favoriteColors)

	// Imprime Bob's favorite color
	fmt.Println("Bob's favorite color is", favoriteColors["Bob"])
}
