package main

import "fmt"

var (
	globalCounter = 0     // package-level variable
	message       = "go!" // package-level
)

func increment() {
	globalCounter++
}

func printStatus() {
	// local shadow example
	message := "local shadow"
	fmt.Println("local:", message)
	fmt.Println("global:", globalCounter)
}

func main() {
	fmt.Println("global message:", message)

	increment()
	increment()
	increment()
	printStatus()

	// Block scope
	x := 10
	{
		x := 20 // new x in inner block
		fmt.Println("inner x:", x)
	}
	fmt.Println("outer x:", x)

	// Short if with init statement
	if y := x * 2; y > 10 {
		fmt.Println("y is large:", y)
	}

	// Loop variable scope
	for i := 0; i < 3; i++ {
		v := i * i
		fmt.Printf("i=%d v=%d\n", i, v)
	}
}
