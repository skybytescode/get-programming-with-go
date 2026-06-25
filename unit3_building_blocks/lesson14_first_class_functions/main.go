package main

import (
	"fmt"
	"sort"
)

// Functions as values
func makeAdder(n int) func(int) int {
	return func(x int) int { return x + n }
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func filter(nums []int, pred func(int) bool) []int {
	var result []int
	for _, n := range nums {
		if pred(n) {
			result = append(result, n)
		}
	}
	return result
}

func reduce(nums []int, init int, fn func(int, int) int) int {
	acc := init
	for _, n := range nums {
		acc = fn(acc, n)
	}
	return acc
}

func compose(f, g func(int) int) func(int) int {
	return func(x int) int { return f(g(x)) }
}

func main() {
	add5 := makeAdder(5)
	add10 := makeAdder(10)
	fmt.Println(add5(3), add10(3))

	counter := makeCounter()
	fmt.Println(counter(), counter(), counter())

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("evens:", evens)

	total := reduce(nums, 0, func(a, b int) int { return a + b })
	fmt.Println("sum:", total)

	product := reduce([]int{1, 2, 3, 4, 5}, 1, func(a, b int) int { return a * b })
	fmt.Println("product:", product)

	double := func(n int) int { return n * 2 }
	addOne := func(n int) int { return n + 1 }
	doubleAndAdd := compose(addOne, double)
	fmt.Println("doubleAndAdd(5):", doubleAndAdd(5))

	// Functions as sort keys
	people := []struct {
		Name string
		Age  int
	}{{"Alice", 30}, {"Bob", 25}, {"Carol", 35}}
	sort.Slice(people, func(i, j int) bool { return people[i].Age < people[j].Age })
	for _, p := range people {
		fmt.Printf("%s (%d)\n", p.Name, p.Age)
	}
}
