package main

import "fmt"

// Variable global
var message string = "Hello from global scope"

func updateMessage() {
    // Esto crea una nueva variable local en lugar de modificar la global
    message = "Hello from function scope"
    fmt.Println("Inside function:", message)
}

func main() {
    fmt.Println("Before function call:", message)
    updateMessage()
    
    // TODO: El mensaje global sigue siendo el valor original
    // Modifica la función updateMessage() para cambiar la variable global
    fmt.Println("After function call:", message)
}
