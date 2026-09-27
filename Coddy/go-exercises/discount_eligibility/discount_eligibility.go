package main

import "fmt"

func main() {
    // Detalles de elegibilidad para el descuento
    age := 40
    isStudent := false
    hasCoupon := false

    isSenior := age >= 65

    // TODO: usa || para combinar isSenior, isStudent y hasCoupon en qualifiesForDiscount
    qualifiesForDiscount := isSenior || isStudent || hasCoupon // Reemplaza esta línea con tu código

    fmt.Println("Is senior?", isSenior)
    fmt.Println("Is student?", isStudent)
    fmt.Println("Has coupon?", hasCoupon)
    fmt.Println("Qualifies for discount?", qualifiesForDiscount)
}
