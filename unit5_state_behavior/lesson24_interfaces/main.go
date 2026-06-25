package main

import (
	"fmt"
	"math"
	"sort"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }
type Triangle struct{ A, B, C float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }
func (c Circle) String() string     { return fmt.Sprintf("Circle(r=%.2f)", c.Radius) }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }
func (r Rectangle) String() string     { return fmt.Sprintf("Rect(%.2fx%.2f)", r.Width, r.Height) }

func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }
func (t Triangle) String() string     { return fmt.Sprintf("Triangle(%.2f,%.2f,%.2f)", t.A, t.B, t.C) }

func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func printShape(s Shape) {
	fmt.Printf("%-30s area=%.4f  perim=%.4f\n", fmt.Sprint(s), s.Area(), s.Perimeter())
}

type Stringer interface {
	String() string
}

func main() {
	shapes := []Shape{
		Circle{5},
		Rectangle{4, 6},
		Triangle{3, 4, 5},
		Circle{2},
		Rectangle{1, 1},
	}

	for _, s := range shapes {
		printShape(s)
	}
	fmt.Printf("Total area: %.4f\n", totalArea(shapes))

	// Sort by area
	sort.Slice(shapes, func(i, j int) bool {
		return shapes[i].Area() < shapes[j].Area()
	})
	fmt.Println("\nSorted by area:")
	for _, s := range shapes {
		fmt.Printf("  %.4f\n", s.Area())
	}

	// Type assertion
	var s Shape = Circle{3}
	if c, ok := s.(Circle); ok {
		fmt.Printf("\nIt's a circle with radius %.2f\n", c.Radius)
	}

	// Empty interface
	var anything interface{} = "hello"
	fmt.Println(anything)
	anything = 42
	fmt.Println(anything)
}
