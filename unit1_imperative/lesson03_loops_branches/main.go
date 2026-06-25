package main

import "fmt"

func main() {
	// if/else
	age := 18
	if age >= 18 {
		fmt.Println("adult")
	} else {
		fmt.Println("minor")
	}

	// for loop
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// while-style
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println("n:", n)

	// switch
	for _, day := range []string{"Monday", "Saturday", "Sunday"} {
		switch day {
		case "Saturday", "Sunday":
			fmt.Println(day, "is a weekend")
		default:
			fmt.Println(day, "is a weekday")
		}
	}

	// FizzBuzz
	for i := 1; i <= 20; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
