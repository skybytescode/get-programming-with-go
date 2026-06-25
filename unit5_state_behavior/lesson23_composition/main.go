package main

import "fmt"

// Composition via embedding

type Engine struct {
	Horsepower int
	Cylinders  int
}

func (e Engine) Start() string {
	return fmt.Sprintf("Engine started (%dHP, %d cyl)", e.Horsepower, e.Cylinders)
}

func (e Engine) String() string {
	return fmt.Sprintf("Engine{%dHP}", e.Horsepower)
}

type GPS struct {
	Lat, Long float64
}

func (g *GPS) SetLocation(lat, long float64) {
	g.Lat = lat
	g.Long = long
}
func (g GPS) Position() string {
	return fmt.Sprintf("(%.4f, %.4f)", g.Lat, g.Long)
}

type Car struct {
	Make  string
	Model string
	Year  int
	Engine
	GPS
}

func (c Car) String() string {
	return fmt.Sprintf("%d %s %s", c.Year, c.Make, c.Model)
}

// Forwarding with override
type Logger struct {
	prefix string
}

func (l Logger) Log(msg string) {
	fmt.Printf("[%s] %s\n", l.prefix, msg)
}

type Service struct {
	Logger
	Name string
}

func (s Service) Log(msg string) {
	s.Logger.Log(fmt.Sprintf("(%s) %s", s.Name, msg))
}

func main() {
	car := Car{
		Make:   "Tesla",
		Model:  "Model S",
		Year:   2024,
		Engine: Engine{Horsepower: 670, Cylinders: 0},
	}
	fmt.Println(car)
	fmt.Println(car.Start()) // promoted from Engine
	car.SetLocation(37.7749, -122.4194)
	fmt.Println("Position:", car.Position())
	fmt.Printf("HP: %d\n", car.Horsepower) // promoted field

	svc := Service{
		Logger: Logger{prefix: "INFO"},
		Name:   "auth",
	}
	svc.Log("user logged in")
	svc.Logger.Log("direct logger call")
}
