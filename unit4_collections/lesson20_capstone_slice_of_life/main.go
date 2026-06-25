package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// Conway's Game of Life

const (
	rows = 10
	cols = 20
)

type Grid [rows][cols]bool

func (g *Grid) Set(r, c int, alive bool) {
	if r >= 0 && r < rows && c >= 0 && c < cols {
		g[r][c] = alive
	}
}

func (g Grid) Alive(r, c int) bool {
	if r < 0 || r >= rows || c < 0 || c >= cols {
		return false
	}
	return g[r][c]
}

func (g Grid) Neighbors(r, c int) int {
	count := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			if g.Alive(r+dr, c+dc) {
				count++
			}
		}
	}
	return count
}

func (g Grid) Next() Grid {
	var next Grid
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			n := g.Neighbors(r, c)
			if g[r][c] {
				next[r][c] = n == 2 || n == 3
			} else {
				next[r][c] = n == 3
			}
		}
	}
	return next
}

func (g Grid) String() string {
	var sb strings.Builder
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if g[r][c] {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (g Grid) Population() int {
	n := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if g[r][c] {
				n++
			}
		}
	}
	return n
}

func main() {
	r := rand.New(rand.NewSource(42))
	var g Grid
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			g[row][col] = r.Intn(4) == 0 // ~25% alive
		}
	}

	fmt.Println("Generation 0 (population:", g.Population(), ")")
	fmt.Print(g)

	for gen := 1; gen <= 5; gen++ {
		g = g.Next()
		fmt.Printf("\nGeneration %d (population: %d)\n", gen, g.Population())
		fmt.Print(g)
	}
}
