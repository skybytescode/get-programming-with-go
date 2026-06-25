package main

import (
	"fmt"
	"math"
)

// Go uses methods on types instead of classes

type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit { return Fahrenheit(c*9/5 + 32) }
func (c Celsius) String() string           { return fmt.Sprintf("%.1f°C", float64(c)) }

// Constructor function (New* convention)
type Coordinate struct {
	D, M, S float64 // degrees, minutes, seconds
	Dir     string
}

func NewCoordinate(d, m, s float64, dir string) Coordinate {
	return Coordinate{d, m, s, dir}
}

func (c Coordinate) Decimal() float64 {
	dec := c.D + c.M/60 + c.S/3600
	if c.Dir == "S" || c.Dir == "W" {
		return -dec
	}
	return dec
}

func (c Coordinate) String() string {
	return fmt.Sprintf("%.0f°%.0f'%.2f\"%s", c.D, c.M, c.S, c.Dir)
}

// Method on a slice type
type IntSlice []int

func (s IntSlice) Sum() int {
	total := 0
	for _, v := range s {
		total += v
	}
	return total
}

func (s IntSlice) Max() int {
	max := s[0]
	for _, v := range s[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func main() {
	temps := []Celsius{-40, 0, 20, 37, 100}
	for _, t := range temps {
		fmt.Printf("%s = %.1f°F\n", t, t.ToFahrenheit())
	}

	lat := NewCoordinate(51, 30, 26.4, "N")
	lon := NewCoordinate(0, 7, 39.9, "W")
	fmt.Printf("London: %s, %s\n", lat, lon)
	fmt.Printf("Decimal: %.6f, %.6f\n", lat.Decimal(), lon.Decimal())

	// Distance between two decimal coordinates (Haversine simplified)
	lat1, lon1 := lat.Decimal(), lon.Decimal()
	lat2, lon2 := 48.8566, 2.3522 // Paris
	dlat := (lat2 - lat1) * math.Pi / 180
	dlon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dlon/2)*math.Sin(dlon/2)
	dist := 6371 * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	fmt.Printf("London to Paris: %.0f km\n", dist)

	nums := IntSlice{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Println("sum:", nums.Sum(), "max:", nums.Max())
}
