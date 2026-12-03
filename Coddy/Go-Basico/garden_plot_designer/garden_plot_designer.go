package main

import (
	"fmt"
	"math"
)

func main() {
	// Read the plant name
	var plantName string
	fmt.Scanln(&plantName)

	// Read the plot area (in square feet)
	var area float64
	fmt.Scan(&area)

	// TODO: Process the plant name to add spaces between each character
	// Hint: Loop through each character and build a new string with spaces
	var spacedName string
	for i, char := range plantName {
		if i > 0 {
			spacedName += " "
		}
		spacedName += string(char)
	}

	// TODO: Calculate the integer part of the square root of the area
	// Hint: Use math.Sqrt() and convert to int
	sqrtArea := int(math.Sqrt(area))

	// TODO: Print the spaced plant name on the first line
	fmt.Println(spacedName)

	// TODO: Print the integer square root on the second line
	fmt.Println(sqrtArea)
}
