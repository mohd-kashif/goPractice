package syncmongo

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Decrements counter by 1 when function completes

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(500 * time.Millisecond) // Simulate work
	fmt.Printf("Worker %d done\n", id)
}

func mainWaitGroup() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // Increment counter for each spawned goroutine
		go worker(i, &wg)
	}

	wg.Wait() // Blocks until counter returns to 0
	fmt.Println("All workers finished!")
}
