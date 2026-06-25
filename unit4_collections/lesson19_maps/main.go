package main

import (
	"fmt"
	"sort"
)

func wordCount(s string) map[string]int {
	counts := make(map[string]int)
	word := ""
	for _, ch := range s + " " {
		if ch == ' ' || ch == ',' || ch == '.' {
			if word != "" {
				counts[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}
	return counts
}

func main() {
	// Map creation
	temperature := map[string]float64{
		"Earth": 14.0,
		"Mars":  -63.0,
		"Venus": 464.0,
	}

	// Access
	fmt.Println("Earth:", temperature["Earth"])
	fmt.Println("Mars:", temperature["Mars"])

	// Check existence
	if temp, ok := temperature["Jupiter"]; ok {
		fmt.Println("Jupiter:", temp)
	} else {
		fmt.Println("Jupiter not found")
	}

	// Add / update
	temperature["Moon"] = -53.0
	temperature["Earth"] = 15.0
	fmt.Println("updated Earth:", temperature["Earth"])

	// Delete
	delete(temperature, "Venus")
	fmt.Println("after delete:", len(temperature))

	// Iterate (sorted for determinism)
	keys := make([]string, 0, len(temperature))
	for k := range temperature {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %-8s %.1f°C\n", k, temperature[k])
	}

	// Word count
	counts := wordCount("the cat sat on the mat the cat")
	fmt.Println("\nword counts:")
	words := make([]string, 0, len(counts))
	for w := range counts {
		words = append(words, w)
	}
	sort.Strings(words)
	for _, w := range words {
		fmt.Printf("  %-8s %d\n", w, counts[w])
	}
}
