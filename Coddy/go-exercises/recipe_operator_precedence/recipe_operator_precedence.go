package main

import "fmt"

func main() {
	// Escalado de receta
	base := 4
	extra := 3
	scale := 2

	// TODO: base + extra * scale, dejando que se aplique la precedencia normal
	withoutParens := base + extra * scale

	// TODO: (base + extra) * scale, forzando la suma primero
	withParens := (base + extra) * scale

	// Banderas de elegibilidad
	a := false
	b := true
	c := true

	// TODO: a && b || c, dejando que se aplique la precedencia normal
	logicWithoutParens := a && b || c

	// TODO: a && (b || c), forzando el OR primero
	logicWithParens := a && (b || c)

	fmt.Println("Without parens:", withoutParens)
	fmt.Println("With parens:", withParens)
	fmt.Println("Logic without parens:", logicWithoutParens)
	fmt.Println("Logic with parens:", logicWithParens)
}
