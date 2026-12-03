package main

import "fmt"

func main() {
    // Este es nuestro arreglo de frutas
    fruits := [5]string{"apple", "banana", "cherry", "date", "elderberry"}
    
    // Crea una variable llamada firstFruit y asígnale el primer elemento del arreglo fruits
    firstFruit := fruits[0]
    
    // Crea una variable llamada thirdFruit y asígnale el tercer elemento del arreglo fruits
    thirdFruit := fruits[2]

    // Imprimir las frutas
    fmt.Println("The first fruit is:", firstFruit)
    fmt.Println("The third fruit is:", thirdFruit)
}
