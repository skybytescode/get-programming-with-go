package main

import (
	"fmt"
	"math/big"
)

func main() {
	// math/big for arbitrary precision integers
	a := new(big.Int).SetInt64(1000000000000000000)
	b := new(big.Int).SetInt64(1000000000000000000)
	result := new(big.Int).Mul(a, b)
	fmt.Println("10^18 * 10^18 =", result)

	// Factorial with big.Int
	fact := new(big.Int).SetInt64(1)
	for i := int64(1); i <= 100; i++ {
		fact.Mul(fact, big.NewInt(i))
	}
	s := fact.String()
	fmt.Printf("100! has %d digits\n", len(s))
	fmt.Printf("100! starts with: %s...\n", s[:10])

	// big.Float
	pi, _ := new(big.Float).SetPrec(256).SetString("3.14159265358979323846264338327950288419716939937510")
	fmt.Printf("Pi (256-bit): %.50f\n", pi)

	// big.Rat for exact fractions
	oneThird := big.NewRat(1, 3)
	twoThirds := big.NewRat(2, 3)
	sum := new(big.Rat).Add(oneThird, twoThirds)
	fmt.Println("1/3 + 2/3 =", sum)

	// Fibonacci with big.Int
	fib := func(n int) *big.Int {
		a, b := big.NewInt(0), big.NewInt(1)
		for i := 0; i < n; i++ {
			a, b = b, new(big.Int).Add(a, b)
		}
		return a
	}
	f100 := fib(100)
	fmt.Printf("Fib(100) = %d\n", f100)
}
