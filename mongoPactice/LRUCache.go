package mongopactice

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
	head := QueueNode{
		prev: nil,
		next: nil,
	}
	tail := QueueNode{
		prev: nil,
		next: nil,
	}
	head.next = &tail
	tail.prev = &head

	return &LRUCache{
		Capacity: capacity,
		head:     &head,
		tail:     &tail,
		lookup:   make(map[string]*QueueNode),
	}, nil
}

func (c *LRUCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exist := c.lookup[key]
	if !exist {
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
	prev := c.head.prev
	c.head.prev.next = node
	node.next = c.head
	c.head.prev = node
	node.prev = prev

}

func (c *LRUCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exist := c.lookup[key]
	if exist {
		c.detachNode(node)
		node.next = nil
		node.prev = nil
		delete(c.lookup, key)
	}
}

func (c *LRUCache) Put(key string, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exist := c.lookup[key]
	if exist {
		node.value = value
		c.detachNode(node)
		c.moveToHead(node)
		return
	}

	if len(c.lookup) >= c.Capacity {
		nodeToRemove := c.tail.prev
		delete(c.lookup, nodeToRemove.key)
		c.detachNode(nodeToRemove)
		nodeToRemove.next = nil
		nodeToRemove.prev = nil

		newNode := &QueueNode{
			key:   key,
			value: value,
		}
		c.moveToHead(newNode)
		c.lookup[key] = newNode
		return
	}

	node = &QueueNode{
		key:   key,
		value: value,
	}
	c.moveToHead(node)
	c.lookup[key] = node

}
