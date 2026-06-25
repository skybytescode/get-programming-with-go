package main

import "fmt"

type Location struct {
	Lat, Long float64
}

func (l Location) String() string {
	ns := "N"
	if l.Lat < 0 {
		ns = "S"
	}
	ew := "E"
	if l.Long < 0 {
		ew = "W"
	}
	return fmt.Sprintf("%.4f°%s %.4f°%s", abs(l.Lat), ns, abs(l.Long), ew)
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

type Planet struct {
	Name     string
	Mass     float64 // kg
	Radius   float64 // km
	Distance float64 // km from Sun
}

func (p Planet) SurfaceGravity() float64 {
	const G = 6.674e-11
	r := p.Radius * 1000 // convert to meters
	return G * p.Mass / (r * r)
}

func (p Planet) String() string {
	return fmt.Sprintf("%s (g=%.2f m/s²)", p.Name, p.SurfaceGravity())
}

type Address struct {
	Street string
	City   string
	Zip    string
}

type Person struct {
	Name    string
	Age     int
	Address // embedded
}

func main() {
	loc := Location{51.5074, -0.1278}
	fmt.Println("London:", loc)

	earth := Planet{
		Name:     "Earth",
		Mass:     5.972e24,
		Radius:   6371,
		Distance: 149_600_000,
	}
	mars := Planet{
		Name:     "Mars",
		Mass:     6.39e23,
		Radius:   3389.5,
		Distance: 227_900_000,
	}
	fmt.Println(earth)
	fmt.Println(mars)

	p := Person{
		Name: "Alice",
		Age:  30,
		Address: Address{
			Street: "123 Main St",
			City:   "Springfield",
			Zip:    "12345",
		},
	}
	fmt.Printf("%s lives at %s, %s %s\n", p.Name, p.Street, p.City, p.Zip)

	// Struct comparison
	loc2 := Location{51.5074, -0.1278}
	fmt.Println("same location:", loc == loc2)

	// Anonymous struct
	config := struct {
		Host string
		Port int
	}{"localhost", 8080}
	fmt.Printf("config: %+v\n", config)
}
