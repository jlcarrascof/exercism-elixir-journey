package main

import "fmt"

func main() {
    // Detalles del solicitante del préstamo
    age := 20
    income := 45000
    creditScore := 600

    isAdult := age >= 18
    hasIncome := income > 30000
    hasGoodCredit := creditScore >= 650

    // TODO: usa && para combinar las tres comprobaciones en isEligible
    isEligible := isAdult && hasIncome && hasGoodCredit // Reemplaza esta línea con tu código

    fmt.Println("Is the applicant eligible for the loan?", isEligible)
}
