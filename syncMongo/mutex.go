package syncmongo

import (
	"fmt"
	"sync"
)

type BankAccount struct {
	mu      sync.Mutex
	balance int
}

func (a *BankAccount) Deposit(amount int) {
	a.mu.Lock()         // Acquire lock: blocks other goroutines from entering
	defer a.mu.Unlock() // Ensure lock is released when function exits
	a.balance += amount
}

func (a *BankAccount) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func mainMutex() {
	account := &BankAccount{}
	var wg sync.WaitGroup

	// 1,000 goroutines depositing $1 each concurrently
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			account.Deposit(1)
		}()
	}

	wg.Wait()
	fmt.Println("Final Balance:", account.Balance()) // Always 1000
}
