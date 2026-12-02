package syncmongo

import (
	"errors"
	"sync"
)

type BlockingQueue[T any] interface {
	Put(item T) error
	Take() (T, error)
	Close() error
}

type ConcurrentBlockingQueue[T any] struct {
	queue    []T
	capacity int
	isClosed bool

	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
}

func NewConcurrentBlockingQueue[T any](
	capacity int,
) (*ConcurrentBlockingQueue[T], error) {
	if capacity <= 0 {
		return nil, errors.New("capacity should be greater than 0")
	}
	q := &ConcurrentBlockingQueue[T]{
		queue:    make([]T, 0, capacity),
		capacity: capacity,
	}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q, nil
}

func (q *ConcurrentBlockingQueue[T]) Put(item T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.isClosed {
		return ErrQueueClosed
	}
	for len(q.queue) >= q.capacity {
		q.notFull.Wait()

		if q.isClosed {
			return ErrQueueClosed
		}
	}
	q.queue = append(q.queue, item)
	q.notEmpty.Signal()
	return nil
}

func (q *ConcurrentBlockingQueue[T]) Take() (T, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var zero T
	for len(q.queue) == 0 && !q.isClosed {
		q.notEmpty.Wait()
	}
	if len(q.queue) == 0 && q.isClosed {
		return zero, ErrQueueClosed
	}
	item := q.queue[0]
	q.queue = q.queue[1:]
	q.notFull.Signal()

	return item, nil
}

func (q *ConcurrentBlockingQueue[T]) Close() error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.isClosed {
		return ErrQueueClosed
	}
	q.isClosed = true
	q.notFull.Broadcast()
	q.notEmpty.Broadcast()
	return nil
}
