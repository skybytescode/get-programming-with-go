package main

import "fmt"

type Grid [9][9]int

func (g Grid) String() string {
	result := ""
	for r := 0; r < 9; r++ {
		if r%3 == 0 && r != 0 {
			result += "------+-------+------\n"
		}
		for c := 0; c < 9; c++ {
			if c%3 == 0 && c != 0 {
				result += "| "
			}
			if g[r][c] == 0 {
				result += ". "
			} else {
				result += fmt.Sprintf("%d ", g[r][c])
			}
		}
		result += "\n"
	}
	return result
}

func (g Grid) IsValid() bool {
	// Check rows
	for r := 0; r < 9; r++ {
		seen := [10]bool{}
		for c := 0; c < 9; c++ {
			v := g[r][c]
			if v == 0 {
				continue
			}
			if seen[v] {
				return false
			}
			seen[v] = true
		}
	}
	// Check columns
	for c := 0; c < 9; c++ {
		seen := [10]bool{}
		for r := 0; r < 9; r++ {
			v := g[r][c]
			if v == 0 {
				continue
			}
			if seen[v] {
				return false
			}
			seen[v] = true
		}
	}
	// Check 3x3 boxes
	for boxR := 0; boxR < 3; boxR++ {
		for boxC := 0; boxC < 3; boxC++ {
			seen := [10]bool{}
			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					v := g[boxR*3+r][boxC*3+c]
					if v == 0 {
						continue
					}
					if seen[v] {
						return false
					}
					seen[v] = true
				}
			}
		}
	}
	return true
}

func (g *Grid) Solve() bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if g[r][c] != 0 {
				continue
			}
			for v := 1; v <= 9; v++ {
				g[r][c] = v
				if g.IsValid() && g.Solve() {
					return true
				}
				g[r][c] = 0
			}
			return false
		}
	}
	return true
}

func main() {
	// Easy puzzle
	puzzle := Grid{
		{5, 3, 0, 0, 7, 0, 0, 0, 0},
		{6, 0, 0, 1, 9, 5, 0, 0, 0},
		{0, 9, 8, 0, 0, 0, 0, 6, 0},
		{8, 0, 0, 0, 6, 0, 0, 0, 3},
		{4, 0, 0, 8, 0, 3, 0, 0, 1},
		{7, 0, 0, 0, 2, 0, 0, 0, 6},
		{0, 6, 0, 0, 0, 0, 2, 8, 0},
		{0, 0, 0, 4, 1, 9, 0, 0, 5},
		{0, 0, 0, 0, 8, 0, 0, 7, 9},
	}

	fmt.Println("Puzzle:")
	fmt.Print(puzzle)
	fmt.Println("Valid:", puzzle.IsValid())

	puzzle.Solve()
	fmt.Println("\nSolution:")
	fmt.Print(puzzle)
	fmt.Println("Valid:", puzzle.IsValid())
}
