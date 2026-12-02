package syncmongo

import (
	"errors"
	"sync"
	"time"
)

type RateLimiter interface {
	Allow(clientID string) bool
}

type RateLimitNode struct {
	mu    sync.Mutex
	queue []time.Time
}

type SlidingWindowRateLimiter struct {
	maxRequests int
	window      time.Duration

	clientMap           map[string]*RateLimitNode
	clientCreationMutex sync.Mutex
}

func NewSlidingWindowRateLimiter(
	maxRequests int,
	window time.Duration,
) (*SlidingWindowRateLimiter, error) {

	if maxRequests < 1 {
		return nil, errors.New("max request should be greater than 0")
	}
	if window <= 0 {
		return nil, errors.New("window should be greater than 0")
	}

	return &SlidingWindowRateLimiter{
		maxRequests: maxRequests,
		window:      window,
		clientMap:   make(map[string]*RateLimitNode),
	}, nil
}

func (rl *SlidingWindowRateLimiter) Allow(clientID string) bool {
	currentTime := time.Now()

	rl.clientCreationMutex.Lock()

	node, exists := rl.clientMap[clientID]

	if !exists {
		node = &RateLimitNode{
			queue: make([]time.Time, 0, rl.maxRequests),
		}

		rl.clientMap[clientID] = node
	}

	rl.clientCreationMutex.Unlock()
	node.mu.Lock()
	defer node.mu.Unlock()
	for len(node.queue) > 0 &&
		currentTime.Sub(node.queue[0]) >= rl.window {

		node.queue = node.queue[1:]
	}

	if len(node.queue) >= rl.maxRequests {
		return false
	}

	node.queue = append(node.queue, currentTime)

	return true
}
