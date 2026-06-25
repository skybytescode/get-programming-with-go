package main

import (
	"fmt"
	"math"
)

func main() {
	// float64 is the default floating-point type
	var x float64 = 3.14
	y := 2.71828

	fmt.Printf("x=%.4f y=%.5f\n", x, y)
	fmt.Printf("x+y=%.5f\n", x+y)
	fmt.Printf("x*y=%.5f\n", x*y)

	// float32 vs float64 precision
	var f32 float32 = 1.0 / 3.0
	var f64 float64 = 1.0 / 3.0
	fmt.Printf("float32: %.10f\n", f32)
	fmt.Printf("float64: %.10f\n", f64)

	// Math package
	fmt.Printf("Pi:   %.10f\n", math.Pi)
	fmt.Printf("E:    %.10f\n", math.E)
	fmt.Printf("Sqrt(2): %.10f\n", math.Sqrt(2))
	fmt.Printf("Pow(2,10): %.0f\n", math.Pow(2, 10))
	fmt.Printf("Floor(3.7): %.0f\n", math.Floor(3.7))
	fmt.Printf("Ceil(3.2): %.0f\n", math.Ceil(3.2))
	fmt.Printf("Round(3.5): %.0f\n", math.Round(3.5))

	// Zero comparison — never use == for floats
	a := 0.1 + 0.2
	fmt.Printf("0.1+0.2=%.17f (not 0.3)\n", a)
	fmt.Println("equal:", math.Abs(a-0.3) < 1e-9)

	// Special values
	fmt.Println("Inf:", math.IsInf(math.Inf(1), 1))
	fmt.Println("NaN:", math.IsNaN(math.NaN()))
}
