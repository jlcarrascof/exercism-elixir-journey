package main

import "fmt"

func main() {
    var score int
    fmt.Scan(&score)

    switch {
    case score >= 90:
        fmt.Println("Gold")
        // TODO: añade fallthrough aquí para que las puntuaciones de 90+ también impriman Silver y Bronze
        fallthrough
    case score >= 70:
        fmt.Println("Silver")
        // TODO: añade fallthrough aquí para que las puntuaciones de 70+ también impriman Bronze
        fallthrough
    case score >= 50:
        fmt.Println("Bronze")
    default:
        fmt.Println("No badge")
    }
}
