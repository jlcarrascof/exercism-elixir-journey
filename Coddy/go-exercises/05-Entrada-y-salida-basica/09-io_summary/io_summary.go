package main

import "fmt"

func main() {
  // Variables dadas
  name := "Gopher"
  age := 5
  height := 0.75
  isActive := true

  // TODO: Usa fmt.Printf para imprimir la línea del nombre de las instrucciones, usando la variable name y el especificador de formato %s
  fmt.Printf("Name: %s\n", name)

  // TODO: Usa fmt.Printf para imprimir la línea de la edad de las instrucciones, usando la variable age y el especificador de formato %d
  fmt.Printf("Age: %d years\n", age)

  // TODO: Use fmt.Printf to print "Height: 0.75 meters" using the height variable and the %.2f format specifier
  fmt.Printf("Height: %.2f meters\n", height)

  // TODO: Usa fmt.Printf para imprimir la línea de activo de las instrucciones, usando la variable isActive y el especificador de formato %t
  fmt.Printf("Active: %t\n", isActive)

  // TODO: Use fmt.Printf to print "Name type: string" using the name variable and the %T format specifier
  fmt.Printf("Name type: %T\n", name)
}
