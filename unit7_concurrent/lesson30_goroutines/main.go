package main

import (
	"fmt"
	"sync"
	"time"
)

func launch(name string, delay time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s: launched\n", name)
	time.Sleep(delay)
	fmt.Printf("%s: complete\n", name)
}

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func main() {
	// Basic goroutines with WaitGroup
	var wg sync.WaitGroup
	missions := []struct {
		name  string
		delay time.Duration
	}{
		{"Rocket A", 30 * time.Millisecond},
		{"Rocket B", 20 * time.Millisecond},
		{"Rocket C", 10 * time.Millisecond},
	}
	for _, m := range missions {
		wg.Add(1)
		go launch(m.name, m.delay, &wg)
	}
	wg.Wait()
	fmt.Println("All missions launched")

	// Pipeline
	nums := generate(1, 2, 3, 4, 5)
	squares := square(nums)
	for v := range squares {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// Fan-out
	results := make(chan string, 10)
	for i := 1; i <= 5; i++ {
		go func(id int) {
			time.Sleep(time.Duration(id) * time.Millisecond)
			results <- fmt.Sprintf("worker %d done", id)
		}(i)
	}
	for i := 0; i < 5; i++ {
		fmt.Println(<-results)
	}
}
