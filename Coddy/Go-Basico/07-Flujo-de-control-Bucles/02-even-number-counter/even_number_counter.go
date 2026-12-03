package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    sum := 0
    // TODO: recorre i desde 1 hasta n inclusive; siempre que i sea par, imprime i y añádelo a sum

    for i := 1; i <= n; i++ {
        if i % 2 == 0 {
            fmt.Println(i)
            sum += i
        }
    }

    fmt.Println("Sum:", sum)
}
