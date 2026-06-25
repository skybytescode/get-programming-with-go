package main

import (
	"fmt"
	"strings"
)

type Animal interface {
	Name() string
	Sound() string
	Legs() int
	String() string
}

type Martian struct {
	name  string
	sound string
	legs  int
}

func (m Martian) Name() string  { return m.name }
func (m Martian) Sound() string { return m.sound }
func (m Martian) Legs() int     { return m.legs }
func (m Martian) String() string {
	return fmt.Sprintf("%s (%d legs, says %q)", m.name, m.legs, m.sound)
}

type Sanctuary struct {
	Name    string
	Animals []Animal
}

func (s *Sanctuary) Add(a Animal) {
	s.Animals = append(s.Animals, a)
}

func (s Sanctuary) Census() {
	fmt.Printf("=== %s Census ===\n", s.Name)
	counts := make(map[int]int) // legs -> count
	for _, a := range s.Animals {
		counts[a.Legs()]++
	}
	legs := []int{}
	for k := range counts {
		legs = append(legs, k)
	}
	fmt.Printf("Total animals: %d\n", len(s.Animals))
	for _, l := range legs {
		fmt.Printf("  %d-legged: %d\n", l, counts[l])
	}
}

func (s Sanctuary) Choir() string {
	sounds := make([]string, len(s.Animals))
	for i, a := range s.Animals {
		sounds[i] = a.Sound()
	}
	return strings.Join(sounds, ", ")
}

func main() {
	sanctuary := Sanctuary{Name: "Martian Animal Sanctuary"}

	creatures := []Martian{
		{"Wookalar", "ROAR", 6},
		{"Blipblop", "bleep", 4},
		{"Zorgon", "SCREECH", 8},
		{"Fluffy", "purr", 4},
		{"Gigantopod", "BOOM", 12},
		{"Whisper", "shhh", 2},
		{"Crabby", "click", 8},
	}

	for _, c := range creatures {
		sanctuary.Add(c)
	}

	for _, a := range sanctuary.Animals {
		fmt.Println(a)
	}
	fmt.Println()

	sanctuary.Census()
	fmt.Println("\nChoir:", sanctuary.Choir())
}
