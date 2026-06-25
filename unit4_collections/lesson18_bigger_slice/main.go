package main

import (
	"fmt"
	"sort"
)

func main() {
	// append grows the slice
	s := []int{1, 2, 3}
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

	s = append(s, 4, 5)
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

	// Watch capacity growth
	var growing []int
	for i := 0; i < 10; i++ {
		growing = append(growing, i)
		fmt.Printf("len=%d cap=%d\n", len(growing), cap(growing))
	}

	// append slice to slice
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}
	ab := append(a, b...)
	fmt.Println("combined:", ab)

	// copy
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)
	n := copy(dst, src)
	fmt.Printf("copied %d elements: %v\n", n, dst)

	// delete element at index i
	s2 := []int{10, 20, 30, 40, 50}
	i := 2 // delete 30
	s2 = append(s2[:i], s2[i+1:]...)
	fmt.Println("after delete:", s2)

	// insert at index
	s3 := []int{1, 2, 4, 5}
	s3 = append(s3[:2], append([]int{3}, s3[2:]...)...)
	fmt.Println("after insert:", s3)

	// sort
	nums := []int{5, 2, 8, 1, 9, 3}
	sort.Ints(nums)
	fmt.Println("sorted:", nums)

	words := []string{"banana", "apple", "cherry", "date"}
	sort.Strings(words)
	fmt.Println("sorted:", words)
}
