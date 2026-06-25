package main

import "fmt"

func main() {
	// Slice as a window into an array
	planets := [...]string{"Mercury", "Venus", "Earth", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune"}

	inner := planets[0:4]
	outer := planets[4:]
	gas := planets[4:6]

	fmt.Println("inner planets:", inner)
	fmt.Println("outer planets:", outer)
	fmt.Println("gas giants:", gas)
	fmt.Printf("len=%d cap=%d\n", len(inner), cap(inner))

	// Modifying through slice affects array
	inner[0] = "mercury"
	fmt.Println("planets[0]:", planets[0])

	// 3-index slice (limit capacity)
	limited := planets[1:3:3] // cap=2
	fmt.Printf("limited: %v len=%d cap=%d\n", limited, len(limited), cap(limited))

	// Nil vs empty slice
	var nilSlice []int
	emptySlice := []int{}
	fmt.Println("nil:", nilSlice == nil, "len:", len(nilSlice))
	fmt.Println("empty:", emptySlice == nil, "len:", len(emptySlice))

	// Slice of slice
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	for _, row := range matrix {
		fmt.Println(row)
	}
}
