package main

import "fmt"

func main() {
	var temp int
	fmt.Scan(&temp)

	// TODO: if temp is greater than 30, print "Heatwave warning!"
	if temp > 30 {
		fmt.Println("Heatwave warning!")
	}

	// TODO: if temp is between 15 and 30 inclusive, print "Pleasant weather."
	if temp >= 15 && temp <= 30 {
		fmt.Println("Pleasant weather.")
	}

	// TODO: if temp is less than 0 or greater than 40, print "Extreme conditions."
	if temp < 0 || temp > 40 {
		fmt.Println("Extreme conditions.")
	}

	fmt.Println("Check complete.")
}
