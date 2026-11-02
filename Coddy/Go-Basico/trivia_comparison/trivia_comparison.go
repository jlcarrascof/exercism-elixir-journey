package main

import "fmt"

func main() {
    roundA1 := 12
    roundA2 := 18
    roundB1 := 15
    roundB2 := 15

    totalA := roundA1 + roundA2
    totalB := roundB1 + roundB2

    // TODO: compara totalA y totalB usando == y almacena en sameTotal
    sameTotal := totalA == totalB

    // TODO: compara roundA1 y roundB1 usando != y almacena en differentFirstRound
    differentFirstRound := roundA1 != roundB1

    teamA := "Hawks"
    teamB := "Hawks"

    // TODO: compara teamA y teamB usando != y almacena en differentNames
    differentNames := teamA != teamB

    fmt.Println("Same total?", sameTotal)
    fmt.Println("Different first round?", differentFirstRound)
    fmt.Println("Different names?", differentNames)
}
