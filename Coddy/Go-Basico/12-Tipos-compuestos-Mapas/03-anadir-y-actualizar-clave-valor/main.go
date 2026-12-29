package main

import (
	"fmt"
	"sort"
)

func main() {
	// Mapa de personas y sus frutas favoritas
	favoriteFruits := map[string]string{
		"Alice": "Apple",
		"Bob":   "Banana",
		"Carol": "Cherry",
	}

	// TODO: Agregar una nueva entrada para "David" con la fruta favorita "Dragon Fruit"
	favoriteFruits["David"] = "Dragon Fruit"

	// TODO: Actualizar la fruta favorita de Bob a "Blueberry"
	favoriteFruits["Bob"] = "Blueberry"

	// Recopilar los nombres (claves) en un slice para ordenarlos
	var names []string
	for person := range favoriteFruits {
		names = append(names, person)
	}
	sort.Strings(names)

	// Imprimir el mapa actualizado en orden ordenado
	fmt.Println("Updated favorite fruits:")
	for _, person := range names {
		fruit := favoriteFruits[person]
		fmt.Printf("%s loves %s\n", person, fruit)
	}
}
