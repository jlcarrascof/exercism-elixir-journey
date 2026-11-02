package main

import "fmt"

// TODO: Completa la función greet que toma un parámetro name
// y devuelve una cadena de saludo

func greet(name string) string {
    return "Hello, " + name + "!"
}

func main() {
    // Estos casos de prueba ya están configurados para ti
    name1 := "Alice"
    name2 := "Bob"
    
    // Probando la función greet
    message1 := greet(name1)
    message2 := greet(name2)
    
    fmt.Println(message1)
    fmt.Println(message2)
}
