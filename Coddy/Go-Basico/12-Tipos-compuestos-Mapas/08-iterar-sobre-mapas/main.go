package main

import (
	"fmt"
	"sort"
)

func main() {
	// Un mapa de calificaciones de estudiantes
	studentGrades := map[string]string{
		"Alice":   "A",
		"Bob":     "B",
		"Charlie": "B+",
		"David":   "A-",
		"Eva":     "C",
	}

	// Reúne los nombres de los estudiantes (claves) en un slice para ordenarlos
	var names []string
	for name := range studentGrades {
		names = append(names, name)
	}
	sort.Strings(names)

	// TODO: Recorre la lista ordenada de nombres de estudiantes
	// e imprime el nombre y la calificación de cada estudiante con el formato:
	// "Student: [name], Grade: [grade]"
	for _, name := range names {
		fmt.Printf("Student: %s, Grade: %s\n", name, studentGrades[name])
	}
}
