package main

import "fmt"

func main() {
	item := "Soda"
	count := 24
	unitPrice := 1.25
	inStock := true

	total := float64(count) * unitPrice

	// TODO: imprime usando Printf:
	// "Item: Soda, Count: 24, Unit price: 1.25, Total: 30.00, In stock: true"
	// item con %s, count con %d, unitPrice con %v, total con %.2f, inStock con %t
	fmt.Printf("Item: %s, Count: %d, Unit price: %v, Total: %.2f, In stock: %t\n", item, count, unitPrice, total, inStock)
}
