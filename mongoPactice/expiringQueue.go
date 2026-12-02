package mongopactice

import (
	"container/heap"
	"errors"
	"sync"
	"time"
)

type Node struct {
	item      string
	expiresAt time.Time
}

type MinHeap []Node

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i].expiresAt.Before(h[j].expiresAt)
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(Node))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[0 : n-1]
	return item
}

type ExpiringQueue struct {
	capacity int
	queue    *MinHeap
	isClosed bool
	mu       sync.Mutex
	notEmpty *sync.Cond // Signaled when items > 0
	notFull  *sync.Cond // Signaled when items < capacity
}

func NewExpiringQueue(capacity int) *ExpiringQueue {
	h := &MinHeap{}
	heap.Init(h)
	queue := &ExpiringQueue{
		capacity: capacity,
		queue:    h,
		isClosed: false,
	}
	queue.notEmpty = sync.NewCond(&queue.mu)
	queue.notFull = sync.NewCond(&queue.mu)
	return queue
}

func (eq *ExpiringQueue) Close() error {
	eq.mu.Lock()
	defer eq.mu.Unlock()

	if eq.isClosed {
		return errors.New("queue is already closed")
	}

	eq.isClosed = true
	return nil
}

func (eq *ExpiringQueue) Put(item string, ttl time.Duration) error {
	eq.mu.Lock()
	defer eq.mu.Unlock()

	if eq.isClosed {
		return errors.New("queue is closed")
	}

	eq.removeExpiredItems()

	for eq.queue.Len() >= eq.capacity {
		eq.notFull.Wait()
	}

	node := Node{
		item:      item,
		expiresAt: time.Now().Add(ttl),
	}
	eq.queue.Push(node)

	eq.notEmpty.Signal()

	return nil
}

func (eq *ExpiringQueue) removeExpiredItems() {
	for (*eq.queue)[0].expiresAt.After(time.Now()) {
		eq.queue.Pop()
	}
}

func (eq *ExpiringQueue) Take() (string, error) {
	eq.mu.Lock()
	defer eq.mu.Unlock()

	if eq.isClosed {
		return "", errors.New("queue is closed")
	}

	eq.removeExpiredItems()

	for eq.queue.Len() == 0 {
		eq.notEmpty.Wait()
	}

	item := eq.queue.Pop().(Node)
	eq.notFull.Signal()
	return item.item, nil

}
