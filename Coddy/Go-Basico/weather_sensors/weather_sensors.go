package main

import "fmt"

func main() {
    sensorA1 := 68
    sensorA2 := 72
    sensorB1 := 75
    sensorB2 := 65

    avgA := (sensorA1 + sensorA2) / 2
    avgB := (sensorB1 + sensorB2) / 2

    // TODO: completa estas comparaciones usando <, >, <=, o >=
    isAvgALessThanAvgB := avgA < avgB // Comprueba si avgA es menor que avgB
    isAvgBGreaterThanAvgA := avgB > avgA // Comprueba si avgB es mayor que avgA
    isAvgALessOrEqualAvgB := avgA <= avgB // Comprueba si avgA es menor o igual que avgB
    isAvgBGreaterOrEqualAvgA := avgB >= avgA // Comprueba si avgB es mayor o igual que avgA

    fmt.Println("Is avgA less than avgB?", isAvgALessThanAvgB)
    fmt.Println("Is avgB greater than avgA?", isAvgBGreaterThanAvgA)
    fmt.Println("Is avgA less than or equal to avgB?", isAvgALessOrEqualAvgB)
    fmt.Println("Is avgB greater than or equal to avgA?", isAvgBGreaterOrEqualAvgA)
}
