package main

import "fmt"

func main() {
	// Variables and basic arithmetic
	var age = 41
	fmt.Println("Age:", age)

	distance := 62100000    // km to Mars
	speed := 28083          // km/h
	hours := distance / speed
	fmt.Println("Hours to Mars:", hours)
	fmt.Printf("Days: %d\n", hours/24)

	// Multiple assignment
	x, y := 10, 3
	fmt.Println("sum:", x+y)
	fmt.Println("diff:", x-y)
	fmt.Println("product:", x*y)
	fmt.Println("quotient:", x/y)
	fmt.Println("remainder:", x%y)

	// Constants
	const lightSpeed = 299792 // km/s
	const secondsPerDay = 86400
	fmt.Printf("Light travels %.0f km/day\n", float64(lightSpeed)*secondsPerDay)

	// fmt verbs
	fmt.Printf("%-10s %5d\n", "age", age)
	fmt.Printf("%-10s %5d\n", "speed", speed)
}
