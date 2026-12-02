package syncmongo

import (
	"container/heap"
	"errors"
	"sync"
	"time"
)

var (
	ErrQueueClosed = errors.New("queue is closed")
	ErrInvalidTTL  = errors.New("ttl must be greater than zero")
	ErrInvalidCap  = errors.New("capacity must be greater than zero")
)

type Node struct {
	item      string
	expiresAt time.Time

	prev *Node
	next *Node

	active bool
}

type expirationHeap []*Node

func (h expirationHeap) Len() int {
	return len(h)
}

func (h expirationHeap) Less(i, j int) bool {
	return h[i].expiresAt.Before(h[j].expiresAt)
}

func (h expirationHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *expirationHeap) Push(x any) {
	*h = append(*h, x.(*Node))
}

func (h *expirationHeap) Pop() any {
	old := *h
	n := len(old)

	node := old[n-1]
	old[n-1] = nil

	*h = old[:n-1]

	return node
}

func (h expirationHeap) Peek() *Node {
	if len(h) == 0 {
		return nil
	}

	return h[0]
}

type ExpiringQueue struct {
	capacity int

	// FIFO linked list.
	head *Node
	tail *Node
	size int

	// Expiration tracking.
	expirations expirationHeap

	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond

	closed bool

	// Wake expiration goroutine when:
	// - a new item is inserted
	// - queue is closed
	wakeExpiration chan struct{}
	stopExpiration chan struct{}
	expirationDone chan struct{}
}

func NewExpiringQueue(capacity int) (*ExpiringQueue, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCap
	}

	q := &ExpiringQueue{
		capacity:       capacity,
		expirations:    make(expirationHeap, 0, capacity),
		wakeExpiration: make(chan struct{}, 1),
		stopExpiration: make(chan struct{}),
		expirationDone: make(chan struct{}),
	}

	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)

	heap.Init(&q.expirations)

	go q.expirationLoop()

	return q, nil
}

func (q *ExpiringQueue) Put(item string, ttl time.Duration) error {
	if ttl <= 0 {
		return ErrInvalidTTL
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.closed {
		return ErrQueueClosed
	}

	q.removeExpiredLocked(time.Now())

	for q.size >= q.capacity {
		if q.closed {
			return ErrQueueClosed
		}

		q.notFull.Wait()

		if q.closed {
			return ErrQueueClosed
		}

		q.removeExpiredLocked(time.Now())
	}

	node := &Node{
		item:      item,
		expiresAt: time.Now().Add(ttl),
		active:    true,
	}

	q.pushBackLocked(node)

	heap.Push(&q.expirations, node)

	q.notEmpty.Signal()

	// The new node might expire before the currently tracked node.
	q.wakeExpirationGoroutine()

	return nil
}

func (q *ExpiringQueue) Take() (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for {
		q.removeExpiredLocked(time.Now())

		if q.head != nil {
			node := q.head

			q.removeNodeLocked(node)

			q.notFull.Signal()

			return node.item, nil
		}

		if q.closed {
			return "", ErrQueueClosed
		}

		q.notEmpty.Wait()
	}
}

func (q *ExpiringQueue) Close() error {
	q.mu.Lock()

	if q.closed {
		q.mu.Unlock()
		return ErrQueueClosed
	}

	q.closed = true

	q.notEmpty.Broadcast()
	q.notFull.Broadcast()

	q.mu.Unlock()

	close(q.stopExpiration)
	q.wakeExpirationGoroutine()

	<-q.expirationDone

	return nil
}

// ------------------------------------------------------------
// FIFO operations
// ------------------------------------------------------------

func (q *ExpiringQueue) pushBackLocked(node *Node) {
	if q.tail == nil {
		q.head = node
		q.tail = node
	} else {
		node.prev = q.tail
		q.tail.next = node
		q.tail = node
	}

	q.size++
}

func (q *ExpiringQueue) removeNodeLocked(node *Node) {
	if !node.active {
		return
	}

	if node.prev != nil {
		node.prev.next = node.next
	} else {
		q.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		q.tail = node.prev
	}

	node.prev = nil
	node.next = nil
	node.active = false

	q.size--
}

// ------------------------------------------------------------
// Expiration
// ------------------------------------------------------------

func (q *ExpiringQueue) removeExpiredLocked(now time.Time) {
	for q.expirations.Len() > 0 {
		node := q.expirations.Peek()

		if node.expiresAt.After(now) {
			break
		}

		heap.Pop(&q.expirations)

		// Take() may already have removed this node.
		if !node.active {
			continue
		}

		q.removeNodeLocked(node)

		q.notFull.Signal()
	}
}

func (q *ExpiringQueue) wakeExpirationGoroutine() {
	select {
	case q.wakeExpiration <- struct{}{}:
	default:
	}
}

// ------------------------------------------------------------
// Expiration goroutine
// ------------------------------------------------------------

func (q *ExpiringQueue) expirationLoop() {
	defer close(q.expirationDone)

	for {
		q.mu.Lock()

		if q.closed {
			q.mu.Unlock()
			return
		}

		next := q.expirations.Peek()

		if next == nil {
			q.mu.Unlock()

			select {
			case <-q.stopExpiration:
				return

			case <-q.wakeExpiration:
				continue
			}
		}

		now := time.Now()

		if !next.expiresAt.After(now) {
			q.removeExpiredLocked(now)
			q.mu.Unlock()
			continue
		}

		waitDuration := time.Until(next.expiresAt)

		q.mu.Unlock()

		timer := time.NewTimer(waitDuration)

		select {
		case <-timer.C:
			// The next iteration will remove expired nodes.

		case <-q.stopExpiration:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return

		case <-q.wakeExpiration:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
	}
}
