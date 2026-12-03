package main

import "fmt"

func main() {
    // Lecturas del sensor: true significa que la puerta/ventana está abierta
    doorOpen := false
    windowOpen := true

    // TODO: usa ! para invertir doorOpen en doorClosed
    doorClosed := !doorOpen // Reemplaza esta línea con tu código

    // TODO: usa ! para invertir windowOpen en windowClosed
    windowClosed := !windowOpen // Reemplaza esta línea con tu código

    // TODO: usa ! en (doorClosed && windowClosed) para obtener isUnsafe
    isUnsafe := !(doorClosed && windowClosed) // Reemplaza esta línea con tu código

    fmt.Println("Door closed?", doorClosed)
    fmt.Println("Window closed?", windowClosed)
    fmt.Println("Is the house unsafe?", isUnsafe)
}
