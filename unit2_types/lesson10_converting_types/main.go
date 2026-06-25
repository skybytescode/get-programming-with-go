package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Numeric conversions (explicit in Go)
	var i int = 42
	var f float64 = float64(i)
	var u uint = uint(f)
	fmt.Printf("int=%d float64=%f uint=%d\n", i, f, u)

	// int <-> string via rune
	r := rune(65)
	fmt.Println("rune(65):", string(r)) // "A"
	fmt.Println("int('A'):", int('A'))  // 65

	// strconv
	n, err := strconv.Atoi("42")
	fmt.Printf("Atoi: %d err=%v\n", n, err)

	_, err2 := strconv.Atoi("abc")
	fmt.Println("bad Atoi:", err2)

	s := strconv.Itoa(123)
	fmt.Println("Itoa:", s)

	f2, _ := strconv.ParseFloat("3.14", 64)
	fmt.Printf("ParseFloat: %.2f\n", f2)

	b, _ := strconv.ParseBool("true")
	fmt.Println("ParseBool:", b)

	fmt.Println("FormatInt:", strconv.FormatInt(255, 16)) // "ff"
	fmt.Println("FormatInt:", strconv.FormatInt(255, 2))  // binary

	// byte/rune/string
	bytes := []byte("Hello")
	bytes[0] = 'h'
	fmt.Println("modified:", string(bytes))

	runes := []rune("Go 世界")
	fmt.Println("runes len:", len(runes))
}
