package main

import "fmt"

func main() {
	// Variables dadas
	age := 25
	score := 85
	isPremium := true

	// TODO: Crea una variable booleana llamada 'isAdult' que verifique si age es mayor o igual a 18
	isAdult := age >= 18

	// TODO: Crea una variable booleana llamada 'isPassing' que verifique si score es mayor o igual a 70
	isPassing := score >= 70

	// TODO: Crea una variable booleana llamada 'isEligible' que verifique si la persona es tanto un adulto Y tiene estatus premium
	isEligible := isAdult && isPremium

	// TODO: Crea una variable booleana llamada 'needsImprovement' que verifique si el score es menor a 70 O si age es menor a 20
	needsImprovement := score < 70 || age < 20

	// TODO: Crea una variable booleana llamada 'isRejected' que sea la NEGACIÓN (opuesto) de isPassing
	isRejected := !isPassing

	// Imprimir resultados
	fmt.Println("Is Adult:", isAdult)
	fmt.Println("Is Passing:", isPassing)
	fmt.Println("Is Eligible:", isEligible)
	fmt.Println("Needs Improvement:", needsImprovement)
	fmt.Println("Is Rejected:", isRejected)
}
