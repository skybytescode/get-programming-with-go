package main

import "fmt"

func main() {
	// Array declaration
	var a [5]int
	fmt.Println("zero:", a)

	b := [5]int{10, 20, 30, 40, 50}
	fmt.Println("b:", b)

	c := [...]string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	fmt.Println("len:", len(c), "val:", c)

	// Accessing and modifying
	b[0] = 100
	fmt.Println("b[0]:", b[0])

	// Iterating
	for i, v := range b {
		fmt.Printf("b[%d] = %d\n", i, v)
	}

	// Arrays are values (copying)
	d := b
	d[0] = 999
	fmt.Println("b[0] after copy mod:", b[0]) // unchanged
	fmt.Println("d[0]:", d[0])

	// Multi-dimensional
	var grid [3][3]int
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = i*3 + j + 1
		}
	}
	for _, row := range grid {
		fmt.Println(row)
	}

	// Array comparison
	x := [3]int{1, 2, 3}
	y := [3]int{1, 2, 3}
	z := [3]int{1, 2, 4}
	fmt.Println("x==y:", x == y)
	fmt.Println("x==z:", x == z)
}
