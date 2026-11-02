package main

import "fmt"

func main() {
  // Variables dadas
  score := 85
  grade := ""
  
  // TODO: Usa una sentencia if para comprobar si score es mayor o igual a 90
  // Si es verdadero, establece grade a "A"
  if score >= 90 {
    grade = "A"
  } else if score >= 80 {
    grade = "B"
  } else if score >= 70 {
    grade = "C"
  } else {
    grade = "F"
  }
  
  // TODO: Imprime el texto exacto de las instrucciones usando la variable grade
  fmt.Println("Grade:", grade)
  
  // TODO: Usa una sentencia switch con la variable grade para imprimir un mensaje
  // Para "A", imprime "Excellent work!"
  // Para "B", imprime el texto exacto de las instrucciones
  // Para "C", imprime "Satisfactory."
  // Para cualquier otra calificación, imprime "You need to improve."
  switch grade {
  case "A":
    fmt.Println("Excellent work!")
  case "B":
    fmt.Println("Good job!")
  case "C":
    fmt.Println("Satisfactory.")
  default:
    fmt.Println("You need to improve.")
  }
}
