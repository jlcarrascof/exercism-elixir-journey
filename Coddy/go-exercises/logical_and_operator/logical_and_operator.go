package main

import "fmt"

func main() {
	// Calificaciones del candidato
	hasExperience := true
	hasEducation := true
	
	// TODO: Usa el operador lógico AND (&&) para verificar si el candidato
	// tiene tanto experiencia COMO educación, guarda el resultado en isQualified
	isQualified := hasExperience && hasEducation // Reemplaza esta línea con tu código
	
	// Imprimir el resultado
	fmt.Println("Does the candidate qualify for the job?", isQualified)
}
