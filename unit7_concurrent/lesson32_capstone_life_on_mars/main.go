package main

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// Concurrent simulation of life on Mars

type Cell struct {
	mu    sync.Mutex
	alive bool
}

type World struct {
	cells [][]Cell
	rows  int
	cols  int
}

func NewWorld(rows, cols int, r *rand.Rand) *World {
	w := &World{rows: rows, cols: cols}
	w.cells = make([][]Cell, rows)
	for i := range w.cells {
		w.cells[i] = make([]Cell, cols)
		for j := range w.cells[i] {
			w.cells[i][j].alive = r.Intn(4) == 0
		}
	}
	return w
}

func (w *World) Alive(r, c int) bool {
	if r < 0 || r >= w.rows || c < 0 || c >= w.cols {
		return false
	}
	w.cells[r][c].mu.Lock()
	defer w.cells[r][c].mu.Unlock()
	return w.cells[r][c].alive
}

func (w *World) Population() int {
	n := 0
	for r := 0; r < w.rows; r++ {
		for c := 0; c < w.cols; c++ {
			if w.Alive(r, c) {
				n++
			}
		}
	}
	return n
}

func (w *World) String() string {
	var sb strings.Builder
	for r := 0; r < w.rows; r++ {
		for c := 0; c < w.cols; c++ {
			if w.Alive(r, c) {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func step(current *World) *World {
	next := &World{rows: current.rows, cols: current.cols}
	next.cells = make([][]Cell, current.rows)
	for i := range next.cells {
		next.cells[i] = make([]Cell, current.cols)
	}

	var wg sync.WaitGroup
	for r := 0; r < current.rows; r++ {
		wg.Add(1)
		go func(row int) {
			defer wg.Done()
			for c := 0; c < current.cols; c++ {
				neighbors := 0
				for dr := -1; dr <= 1; dr++ {
					for dc := -1; dc <= 1; dc++ {
						if dr == 0 && dc == 0 {
							continue
						}
						if current.Alive(row+dr, c+dc) {
							neighbors++
						}
					}
				}
				alive := current.Alive(row, c)
				if alive {
					next.cells[row][c].alive = neighbors == 2 || neighbors == 3
				} else {
					next.cells[row][c].alive = neighbors == 3
				}
			}
		}(r)
	}
	wg.Wait()
	return next
}

func main() {
	start := time.Now()
	r := rand.New(rand.NewSource(42))
	world := NewWorld(8, 16, r)

	fmt.Printf("Generation 0 (pop=%d):\n", world.Population())
	fmt.Print(world)

	for gen := 1; gen <= 5; gen++ {
		world = step(world)
		fmt.Printf("\nGeneration %d (pop=%d):\n", gen, world.Population())
		fmt.Print(world)
	}

	fmt.Printf("\nSimulation complete in %v\n", time.Since(start))
}
