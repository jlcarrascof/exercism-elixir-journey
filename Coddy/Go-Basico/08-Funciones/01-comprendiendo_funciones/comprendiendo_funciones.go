package main

import "fmt"

// TODO: Completa la función greet que toma un parámetro name
// y devuelve una cadena de saludo en el formato: "Hello, " + name + "!"
// Ejemplo: si name es "Gopher", devuelve el texto exacto de las instrucciones
func greet(name string) string {
    // Tu código aquí
    return "Hello, " + name + "!"
}

func main() {
    // Prueba la función con un nombre predefinido
    name := "Gopher"
    message := greet(name)
    fmt.Println(message)

    // Salida esperada: Hello, Gopher!
}
