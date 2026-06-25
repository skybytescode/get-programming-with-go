package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Mutex-protected bank account
type Account struct {
	mu      sync.RWMutex
	balance int
}

func (a *Account) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

func (a *Account) Withdraw(amount int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if amount > a.balance {
		return fmt.Errorf("insufficient funds: have %d, want %d", a.balance, amount)
	}
	a.balance -= amount
	return nil
}

func (a *Account) Balance() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.balance
}

// Channel-based state
func counterActor() (inc, done chan struct{}, get chan int) {
	inc = make(chan struct{})
	done = make(chan struct{})
	get = make(chan int)
	go func() {
		count := 0
		for {
			select {
			case <-inc:
				count++
			case get <- count:
			case <-done:
				return
			}
		}
	}()
	return
}

func main() {
	// Concurrent deposits
	acct := &Account{}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			acct.Deposit(10)
		}()
	}
	wg.Wait()
	fmt.Println("balance after 100 deposits of 10:", acct.Balance())

	err := acct.Withdraw(500)
	fmt.Println("withdraw 500:", err)
	err = acct.Withdraw(100)
	fmt.Println("withdraw 100:", err)
	fmt.Println("final balance:", acct.Balance())

	// Atomic counter
	var counter int64
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	fmt.Println("atomic counter:", counter)

	// Channel-based actor
	inc, done, get := counterActor()
	for i := 0; i < 5; i++ {
		inc <- struct{}{}
	}
	fmt.Println("actor count:", <-get)
	close(done)
}
