package main

import (
	"fmt"
	"math"
)

func main() {
	// Integer types
	var i8 int8 = 127
	var i16 int16 = 32767
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	fmt.Println("int8 max:", i8)
	fmt.Println("int16 max:", i16)
	fmt.Println("int32 max:", i32)
	fmt.Println("int64 max:", i64)

	var u8 uint8 = 255
	var u16 uint16 = 65535
	fmt.Println("uint8 max:", u8, "uint16 max:", u16)

	// Default int (platform width — 64 on 64-bit)
	count := 42
	fmt.Printf("count type: %T value: %d\n", count, count)

	// Overflow wraps
	var b uint8 = 255
	b++
	fmt.Println("uint8 overflow:", b)

	// Integer math
	fmt.Println("17/5 =", 17/5)
	fmt.Println("17%5 =", 17%5)

	// Bitwise operators
	a, bv := 0b1100, 0b1010
	fmt.Printf("AND: %04b\n", a&bv)
	fmt.Printf("OR:  %04b\n", a|bv)
	fmt.Printf("XOR: %04b\n", a^bv)
	fmt.Printf("SHL: %04b\n", a<<1)
	fmt.Printf("SHR: %04b\n", a>>1)

	fmt.Println("MaxInt8:", math.MaxInt8)
	fmt.Println("MinInt8:", math.MinInt8)
}
