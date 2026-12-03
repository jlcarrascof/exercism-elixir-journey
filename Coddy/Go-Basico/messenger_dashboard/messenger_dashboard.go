package main

import "fmt"

func main() {
	// Read the messenger's delivery points, weight, and hours
	var points int
	var weight int
	var hours int
	fmt.Scan(&points, &weight, &hours)

	// TODO: Determine the reward tier based on points
	// Bronze: 0-99 points
	// Silver: 100-299 points
	// Gold: 300-599 points
	// Platinum: 600+ points
	var tier string
	if points < 100 {
		tier = "Bronze"
	} else if points < 300 {
		tier = "Silver"
	} else if points < 600 {
		tier = "Gold"
	} else {
		tier = "Platinum"
	}

	// TODO: Calculate daily caffeine limit (3mg per kg of body weight)
	var caffeineLimit int
	caffeineLimit = weight * 3

	// TODO: Calculate hydration needs (2 liters base + 0.5 liters per hour)
	var waterNeeded float64
	waterNeeded = 2.0 + float64(hours)*0.5

	// Print the results
	fmt.Println(tier)
	fmt.Println(caffeineLimit)
	fmt.Println(waterNeeded)
}
