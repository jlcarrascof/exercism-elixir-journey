package main

import "fmt"

func main() {
    account_a := 500
    account_b := 100

    // TODO: account_a += 150, luego print account_a
    account_a += 150
    fmt.Println(account_a)

    // TODO: account_b += account_a % 100, luego print account_b
    account_b += account_a % 100
    fmt.Println(account_b)

    // TODO: account_a -= 75, luego print account_a
    account_a -= 75
    fmt.Println(account_a)

    // TODO: account_a *= 2, luego print account_a
    account_a *= 2
    fmt.Println(account_a)

    // TODO: account_b /= 3, luego print account_b
    account_b /= 3
    fmt.Println(account_b)

    // TODO: account_a %= 300, luego print account_a
    account_a %= 300
    fmt.Println(account_a)
}
