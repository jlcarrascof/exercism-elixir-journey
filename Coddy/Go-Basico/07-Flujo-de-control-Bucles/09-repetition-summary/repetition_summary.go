package main

import "fmt"

func main() {
  // TODO: Escribe un bucle for que imprima los números del 1 al 5
  // Cada número debe estar en su propia línea
  
  for i := 1; i <= 5; i++ {
      fmt.Println(i)
  }
  
  // TODO: Imprime una línea en blanco para separación
  
  fmt.Println()
  
  // TODO: Escribe un bucle for que calcule la suma de los números del 1 al 5
  // Almacena el resultado en una variable llamada 'sum'
  // Después del bucle, imprime el texto exacto de las instrucciones
  
  sum := 0
  for i := 1; i <= 5; i++ {
      sum += i
  }
  fmt.Println("Sum:", sum)
  
  // TODO: Imprime una línea en blanco para separación
  
  fmt.Println()
  
  // TODO: Escribe un bucle for que comience en 10 y cuente hacia atrás hasta 1
  // Cada número debe estar en su propia línea
  
  for i := 10; i >= 1; i-- {
      fmt.Println(i)
  }
}
