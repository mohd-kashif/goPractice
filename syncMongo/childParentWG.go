package syncmongo

import (
	"fmt"

	"sync"
	"time"
)

func childWorker(parentID, childID int, wg *sync.WaitGroup) {
	defer wg.Done() // Signal that this child goroutine is finished

	fmt.Printf("   ├── Child %d.%d started\n", parentID, childID)
	time.Sleep(300 * time.Millisecond) // Simulate work
	fmt.Printf("   └── Child %d.%d done\n", parentID, childID)
}

func parentWorker(parentID int, wg *sync.WaitGroup) {
	defer wg.Done() // Signal that this parent goroutine is finished

	fmt.Printf("Parent %d started\n", parentID)

	// Spawn child goroutines from within this parent goroutine
	for j := 1; j <= 2; j++ {
		wg.Add(1) // MUST increment before spawning the child goroutine
		go childWorker(parentID, j, wg)
	}

	fmt.Printf("Parent %d finished spawning children\n", parentID)
}

func mainw() {
	var wg sync.WaitGroup

	// Spawn 2 parent goroutines
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go parentWorker(i, &wg)
	}

	// Wait blocks until the counter goes back to zero
	wg.Wait()
	fmt.Println("\nAll parent and child goroutines completed successfully. Exiting main!")
}
