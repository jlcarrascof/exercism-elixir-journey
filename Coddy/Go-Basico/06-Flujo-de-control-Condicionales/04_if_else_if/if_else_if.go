package main

import "fmt"

func main() {
	var age int
	fmt.Scan(&age)

	// TODO: if age is under 12, print "Child ticket: $5"
	// otherwise, if age is 65 or older, print "Senior ticket: $6"
	// otherwise, print "Adult ticket: $12"
	if age < 12 {
		fmt.Println("Child ticket: $5")
	} else if age >= 65 {
		fmt.Println("Senior ticket: $6")
	} else {
		fmt.Println("Adult ticket: $12")
	}

	fmt.Println("Thanks for visiting!")
}
