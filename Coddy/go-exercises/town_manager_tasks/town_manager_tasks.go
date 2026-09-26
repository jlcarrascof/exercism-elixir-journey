package main

import "fmt"

func main() {
	// Read hourly rate and overtime hours
	var hourlyRate float64
	var overtimeHours float64
	fmt.Scan(&hourlyRate, &overtimeHours)

	// Read two ID codes
	var id1, id2 string
	fmt.Scan(&id1, &id2)

	// Read monthly purchase count
	var purchases int
	fmt.Scan(&purchases)

	// TODO: Calculate overtime pay (overtime hours × hourly rate × 2)
	var overtimePay float64
	overtimePay = overtimeHours * hourlyRate * 2

	// TODO: Count matching characters at same positions in both IDs
	var matchingChars int
	minLen := len(id1)
	if len(id2) < minLen {
		minLen = len(id2)
	}

	for i := 0; i < minLen; i++ {
		if id1[i] == id2[i] {
			matchingChars++
		}
	}

	// TODO: Determine customer segment based on purchases
	// "bronze" for under 10, "silver" for 10-49, "gold" for 50 or more
	var segment string
	if purchases < 10 {
		segment = "bronze"
	} else if purchases < 50 {
		segment = "silver"
	} else {
		segment = "gold"
	}

	// Print results
	fmt.Println(overtimePay)
	fmt.Println(matchingChars)
	fmt.Println(segment)
}
