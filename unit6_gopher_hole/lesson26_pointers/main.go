package main

import "fmt"

func doubleValue(n int) int {
	return n * 2
}

func doublePointer(n *int) {
	*n *= 2
}

func newInt(n int) *int {
	return &n
}

type Stats struct {
	Count int
	Total float64
}

func (s *Stats) Add(v float64) {
	s.Count++
	s.Total += v
}

func (s Stats) Mean() float64 {
	if s.Count == 0 {
		return 0
	}
	return s.Total / float64(s.Count)
}

func main() {
	x := 10
	fmt.Println("before:", x)
	y := doubleValue(x)
	fmt.Println("after doubleValue:", x, "returned:", y)

	doublePointer(&x)
	fmt.Println("after doublePointer:", x)

	// Pointer basics
	p := &x
	fmt.Printf("p=%v *p=%v\n", p, *p)
	*p = 100
	fmt.Println("x via *p=100:", x)

	// new()
	q := new(int)
	*q = 42
	fmt.Println("new int:", *q)

	// Function returning pointer
	r := newInt(7)
	fmt.Println("newInt(7):", *r)

	// Pointer to struct
	s := &Stats{}
	s.Add(10)
	s.Add(20)
	s.Add(30)
	fmt.Printf("count=%d total=%.0f mean=%.2f\n", s.Count, s.Total, s.Mean())

	// Pointer comparison
	a := 5
	p1 := &a
	p2 := &a
	p3 := newInt(5)
	fmt.Println("p1==p2:", p1 == p2)    // same address
	fmt.Println("p1==p3:", p1 == p3)    // different addresses
	fmt.Println("*p1==*p3:", *p1 == *p3) // same value
}
