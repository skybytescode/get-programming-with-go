package main

import (
	"fmt"
	"math"
)

// Multiple return values
func minMax(nums []float64) (min, max float64) {
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return
}

// Variadic
func sum(nums ...float64) float64 {
	total := 0.0
	for _, n := range nums {
		total += n
	}
	return total
}

// Recursive
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// Higher-order
func apply(nums []float64, fn func(float64) float64) []float64 {
	result := make([]float64, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

func main() {
	nums := []float64{3.14, 1.41, 2.71, 1.73, 2.23}
	min, max := minMax(nums)
	fmt.Printf("min=%.2f max=%.2f\n", min, max)

	fmt.Printf("sum=%.2f\n", sum(1, 2, 3, 4, 5))
	fmt.Printf("sum=%.2f\n", sum(nums...))

	for i := 0; i <= 10; i++ {
		fmt.Printf("%d! = %d\n", i, factorial(i))
	}

	squares := apply(nums, func(x float64) float64 { return x * x })
	roots := apply(nums, math.Sqrt)
	fmt.Println("squares:", squares)
	fmt.Println("roots:", roots)
}
