package main

import "fmt"

func main() {
    var name string
    var age int

    fmt.Print("Name: ")
    fmt.Scan(&name)

    fmt.Print("Age: ")
    // TODO: lee la edad del visitante en la variable 'age' usando fmt.Scan
    fmt.Scan(&age)

    // TODO: calcula yearsLeft como 100 menos age
    yearsLeft := 100 - age

    // TODO: print "Hello NAME! Years until you turn 100: N\n"
    // usando %s para name y %d para yearsLeft
    fmt.Printf("Hello %s! Years until you turn 100: %d\n", name, yearsLeft)
}
