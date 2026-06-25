package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Sentinel errors
var (
	ErrDivByZero    = errors.New("division by zero")
	ErrNegativeSqrt = errors.New("square root of negative number")
)

// Custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field %q - %s", e.Field, e.Message)
}

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

func safeSqrt(n float64) (float64, error) {
	if n < 0 {
		return 0, fmt.Errorf("safeSqrt(%g): %w", n, ErrNegativeSqrt)
	}
	result := 0.0
	// Newton's method
	x := n
	for i := 0; i < 100; i++ {
		x = (x + n/x) / 2
	}
	result = x
	return result, nil
}

func validateAge(age string) (int, error) {
	n, err := strconv.Atoi(age)
	if err != nil {
		return 0, &ValidationError{Field: "age", Message: "must be a number"}
	}
	if n < 0 || n > 150 {
		return 0, &ValidationError{Field: "age", Message: fmt.Sprintf("must be 0-150, got %d", n)}
	}
	return n, nil
}

func main() {
	// Basic error handling
	r, err := safeDivide(10, 3)
	fmt.Printf("10/3 = %.4f err=%v\n", r, err)

	_, err2 := safeDivide(10, 0)
	fmt.Println("10/0:", err2)
	fmt.Println("is ErrDivByZero:", errors.Is(err2, ErrDivByZero))

	// Wrapped errors
	r2, err3 := safeSqrt(16)
	fmt.Printf("sqrt(16) = %.4f err=%v\n", r2, err3)

	_, err4 := safeSqrt(-4)
	fmt.Println("sqrt(-4):", err4)
	fmt.Println("unwrapped:", errors.Is(err4, ErrNegativeSqrt))

	// Custom error type
	for _, input := range []string{"25", "abc", "-5", "200"} {
		age, err := validateAge(input)
		if err != nil {
			var ve *ValidationError
			if errors.As(err, &ve) {
				fmt.Printf("field=%q: %s\n", ve.Field, ve.Message)
			}
		} else {
			fmt.Printf("valid age: %d\n", age)
		}
	}
}
