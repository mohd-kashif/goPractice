package syncmongo

import (
	"errors"
	"sync"
)

type Cache interface {
	Get(key string) (string, bool)
	Put(key string, value string)
	Delete(key string)
}

type QueueNode struct {
	key   string
	value string
	next  *QueueNode
	prev  *QueueNode
}

type LRUCache struct {
	Capacity int
	mu       sync.Mutex
	head     *QueueNode
	tail     *QueueNode
	lookup   map[string]*QueueNode
}

func NewLRUCache(capacity int) (*LRUCache, error) {
	if capacity < 1 {
		return nil, errors.New("capacity should be greater than 0")
	}

	head := &QueueNode{}
	tail := &QueueNode{}

	// Sentinel nodes:
	// head <-> tail
	head.next = tail
	tail.prev = head

	return &LRUCache{
		Capacity: capacity,
		head:     head,
		tail:     tail,
		lookup:   make(map[string]*QueueNode),
	}, nil
}

func (c *LRUCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exists := c.lookup[key]
	if !exists {
		return "", false
	}

	c.detachNode(node)
	c.moveToHead(node)

	return node.value, true
}

func (c *LRUCache) detachNode(node *QueueNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *LRUCache) moveToHead(node *QueueNode) {
	// FIX:
	// Insert immediately after the head sentinel.
	// The original code used c.head.prev, which is nil.
	node.prev = c.head
	node.next = c.head.next

	c.head.next.prev = node
	c.head.next = node
}

func (c *LRUCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exists := c.lookup[key]
	if !exists {
		return
	}

	c.detachNode(node)
	delete(c.lookup, key)

	node.prev = nil
	node.next = nil
}

func (c *LRUCache) Put(key string, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update existing entry and mark it most recently used.
	if node, exists := c.lookup[key]; exists {
		node.value = value
		c.detachNode(node)
		c.moveToHead(node)
		return
	}

	// Evict least recently used entry if at capacity.
	if len(c.lookup) >= c.Capacity {
		lru := c.tail.prev

		c.detachNode(lru)
		delete(c.lookup, lru.key)

		lru.prev = nil
		lru.next = nil
	}

	// Insert new entry as most recently used.
	node := &QueueNode{
		key:   key,
		value: value,
	}

	c.moveToHead(node)
	c.lookup[key] = node
}

var _ Cache = (*LRUCache)(nil)
