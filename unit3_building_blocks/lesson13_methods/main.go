package main

import (
	"fmt"
	"math"
)

type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}
func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}
func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

type Point struct{ X, Y float64 }

func (p Point) Distance(other Point) float64 {
	dx := p.X - other.X
	dy := p.Y - other.Y
	return math.Sqrt(dx*dx + dy*dy)
}

func (p *Point) Scale(factor float64) {
	p.X *= factor
	p.Y *= factor
}

func (p Point) String() string {
	return fmt.Sprintf("(%.2f, %.2f)", p.X, p.Y)
}

type Counter struct{ n int }

func (c *Counter) Increment()    { c.n++ }
func (c *Counter) Reset()        { c.n = 0 }
func (c Counter) Value() int     { return c.n }
func (c Counter) String() string { return fmt.Sprintf("Counter(%d)", c.n) }

func main() {
	boiling := Celsius(100)
	fmt.Printf("%s = %.1f°F\n", boiling, boiling.ToFahrenheit())

	bodyTemp := Fahrenheit(98.6)
	fmt.Printf("%.1f°F = %s\n", bodyTemp, bodyTemp.ToCelsius())

	p1 := Point{0, 0}
	p2 := Point{3, 4}
	fmt.Printf("distance %s to %s = %.2f\n", p1, p2, p1.Distance(p2))
	p1.Scale(2)
	fmt.Println("scaled p1:", p1)

	c := &Counter{}
	c.Increment()
	c.Increment()
	c.Increment()
	fmt.Println(c)
	c.Reset()
	fmt.Println(c)
}
