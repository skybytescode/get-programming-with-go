package main

import (
	"fmt"
	"math/rand"
)

const (
	distance = 62100000 // km, Earth to Mars (avg)
	speed    = 28083    // km/h, New Horizons probe speed
)

type Passenger struct {
	Name   string
	Planet string
}

func generateTicketID(r *rand.Rand) string {
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"
	id := make([]byte, 8)
	for i := 0; i < 4; i++ {
		id[i] = letters[r.Intn(len(letters))]
	}
	for i := 4; i < 8; i++ {
		id[i] = digits[r.Intn(len(digits))]
	}
	return string(id)
}

func travelTime() (days int, hours int) {
	totalHours := distance / speed
	days = totalHours / 24
	hours = totalHours % 24
	return
}

func printTicket(p Passenger, ticketID string) {
	days, hrs := travelTime()
	fmt.Println("================================")
	fmt.Printf("  SPACELINE: Solar Express\n")
	fmt.Printf("  PASSENGER: %s\n", p.Name)
	fmt.Printf("  FROM:      Earth\n")
	fmt.Printf("  TO:        %s\n", p.Planet)
	fmt.Printf("  DURATION:  %d days %d hours\n", days, hrs)
	fmt.Printf("  TICKET:    %s\n", ticketID)
	fmt.Println("================================")
}

func main() {
	r := rand.New(rand.NewSource(42))

	passengers := []Passenger{
		{"Alice Martian", "Mars"},
		{"Bob Spacewalker", "Mars"},
		{"Carol Explorer", "Mars"},
	}

	for _, p := range passengers {
		ticketID := generateTicketID(r)
		printTicket(p, ticketID)
	}
}
