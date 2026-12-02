package syncmongo

import (
	"sync"
)

type BoundedQueue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond // Signaled when items > 0
	notFull  *sync.Cond // Signaled when items < capacity
	items    []string
	capacity int
}

func NewBoundedQueue(capacity int) *BoundedQueue {
	q := &BoundedQueue{
		capacity: capacity,
		items:    make([]string, 0, capacity),
	}
	// Both Cond variables share the SAME underlying mutex lock
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

func (q *BoundedQueue) Push(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// 1. BLOCK if queue is FULL
	for len(q.items) == q.capacity {
		q.notFull.Wait() // Suspends producer until a Pop() frees up space
	}

	q.items = append(q.items, item)

	// 2. SIGNAL consumers waiting on empty queue
	q.notEmpty.Signal()
}

func (q *BoundedQueue) Pop() string {
	q.mu.Lock()
	defer q.mu.Unlock()

	// 1. BLOCK if queue is EMPTY
	for len(q.items) == 0 {
		q.notEmpty.Wait() // Suspends consumer until a Push() adds an item
	}

	item := q.items[0]
	q.items = q.items[1:]

	// 2. SIGNAL producers waiting on full queue
	q.notFull.Signal()

	return item
}
