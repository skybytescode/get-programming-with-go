package main

import "fmt"

type Celsius float64
type Fahrenheit float64
type Kelvin float64

func (c Celsius) ToFahrenheit() Fahrenheit { return Fahrenheit(c*9/5 + 32) }
func (c Celsius) ToKelvin() Kelvin         { return Kelvin(c + 273.15) }
func (f Fahrenheit) ToCelsius() Celsius    { return Celsius((f - 32) * 5 / 9) }
func (k Kelvin) ToCelsius() Celsius        { return Celsius(k - 273.15) }

func printTable(rows [][3]float64) {
	fmt.Printf("%-10s %-12s %-10s\n", "Celsius", "Fahrenheit", "Kelvin")
	fmt.Println("---------------------------------")
	for _, row := range rows {
		fmt.Printf("%-10.1f %-12.1f %-10.2f\n", row[0], row[1], row[2])
	}
}

func main() {
	// Generate temperature table
	var rows [][3]float64
	for c := Celsius(-40); c <= 150; c += 10 {
		rows = append(rows, [3]float64{
			float64(c),
			float64(c.ToFahrenheit()),
			float64(c.ToKelvin()),
		})
	}
	printTable(rows)

	// Special temperatures
	fmt.Println()
	specials := []struct {
		name string
		c    Celsius
	}{
		{"Absolute zero", -273.15},
		{"Water freezes", 0},
		{"Body temp", 37},
		{"Water boils", 100},
	}
	for _, s := range specials {
		fmt.Printf("%-15s: %6.2f°C = %6.2f°F = %.2fK\n",
			s.name, s.c, s.c.ToFahrenheit(), s.c.ToKelvin())
	}
}
