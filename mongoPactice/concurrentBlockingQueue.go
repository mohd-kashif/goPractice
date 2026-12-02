package mongopactice

import (
	"errors"
	"sync"
)

type BlockingQueue[T any] interface {
	Put(item T) error
	Take() (*T, error)
	Close() error
}

type ConcurrentBlockingQueue[T any] struct {
	queue    []T
	capacity int
	isClosed bool
	mu       sync.Mutex
	notFull  sync.Cond
	notEmpty sync.Cond
}

func NewConcurrentBlockingQueue[T any](capacity int) (*ConcurrentBlockingQueue[T], error) {
	if capacity <= 0 {
		return nil, errors.New("capacity should be greater than 0")
	}
	blockingQueue := ConcurrentBlockingQueue[T]{
		queue:    []T{},
		capacity: capacity,
		isClosed: false,
	}
	blockingQueue.notEmpty = *sync.NewCond(&blockingQueue.mu)
	blockingQueue.notFull = *sync.NewCond(&blockingQueue.mu)
	return &blockingQueue, nil
}

func (q *ConcurrentBlockingQueue[T]) Put(item T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.isClosed {
		return errors.New("queue is closed")
	}

	for len(q.queue) >= q.capacity {
		q.notFull.Wait()
	}

	q.queue = append(q.queue, item)

	q.notEmpty.Signal()
	return nil
}

func (q *ConcurrentBlockingQueue[T]) Take() (*T, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.isClosed {
		return nil, errors.New("queue is closed")
	}

	for len(q.queue) == 0 {
		q.notEmpty.Wait()
	}

	item := q.queue[0]
	q.queue = q.queue[1:]
	q.notFull.Signal()

	return &item, nil
}

func (q *ConcurrentBlockingQueue[T]) Close() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.isClosed {
		return errors.New("queue is closed")
	}

	for len(q.queue) < q.capacity {
		q.notFull.Broadcast()
	}

	for len(q.queue) > 0 {
		q.notEmpty.Broadcast()
	}

	return nil
}
