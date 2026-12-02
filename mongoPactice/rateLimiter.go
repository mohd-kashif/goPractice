package mongopactice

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
	maxRequests         int
	window              time.Duration
	clientMap           map[string]*RateLimitNode
	clientCreationMutex sync.Mutex
}

func NewSlidingWindowRateLimiter(maxRequests int, window time.Duration) (*SlidingWindowRateLimiter, error) {
	if maxRequests < 1 {
		return nil, errors.New("max request should be greater than 0")
	}

	if window < 0 {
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
	node := rl.clientMap[clientID]

	rl.clientCreationMutex.Lock()
	if node == nil {
		newNode := RateLimitNode{
			queue: []time.Time{currentTime},
		}
		rl.clientMap[clientID] = &newNode
	}
	rl.clientCreationMutex.Unlock()

	node.mu.Lock()
	defer node.mu.Unlock()

	currentWindow := currentTime.Sub(node.queue[0])
	for len(node.queue) > 0 && currentWindow >= rl.window {
		node.queue = node.queue[1:]
		currentWindow = currentTime.Sub(node.queue[0])
	}

	if len(node.queue) >= rl.maxRequests {
		return false
	}
	node.queue = append(node.queue, currentTime)
	return true
}
