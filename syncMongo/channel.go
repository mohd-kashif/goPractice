package syncmongo

import (
	"fmt"
	"time"
)

func producer(ch chan<- string) {
	for i := 1; i <= 3; i++ {
		ch <- fmt.Sprintf("Task %d", i) // Send value into channel
		time.Sleep(200 * time.Millisecond)
	}
	close(ch) // Always close channel when done sending
}

func mainChannel() {
	// Unbuffered channel: Send and Receive block until both sides are ready
	ch := make(chan string)

	go producer(ch)

	// Range loop automatically receives until channel is closed
	for task := range ch {
		fmt.Println("Received:", task)
	}

	fmt.Println("Pipeline finished!")
}
