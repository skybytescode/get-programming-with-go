package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	// Strings are UTF-8 encoded byte slices
	s := "Hello, 世界! 🌍"
	fmt.Println(s)
	fmt.Println("bytes:", len(s))
	fmt.Println("runes:", utf8.RuneCountInString(s))

	// Rune iteration (Unicode code points)
	for i, r := range s {
		if i < 10 || r > 127 {
			fmt.Printf("  [%2d] U+%04X %c\n", i, r, r)
		}
	}

	// Runes
	r := '世'
	fmt.Printf("rune: %c U+%04X %d\n", r, r, r)

	// String builder
	var sb strings.Builder
	words := []string{"Go", "is", "awesome"}
	for i, w := range words {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(w)
	}
	fmt.Println(sb.String())

	// String ops
	fmt.Println(strings.ToUpper("hello"))
	fmt.Println(strings.ToTitle("world"))
	fmt.Println(strings.TrimSpace("  spaces  "))
	fmt.Println(strings.Split("a,b,c", ","))
	fmt.Println(strings.Join([]string{"x", "y", "z"}, "-"))
	fmt.Println(strings.Replace("aabbcc", "b", "X", 1))
	fmt.Println(strings.Count("cheese", "e"))
}
