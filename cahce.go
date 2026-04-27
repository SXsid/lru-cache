package main

import "sync"

type node struct {
	key  string
	val  any
	next *node
	prev *node
}
type lruCache struct {
	mu     sync.Mutex
	lookup map[string]*node
	size   int
	len    int
	head   *node
	tail   *node
}

func NewLruCache(size int) LruCache {
	return &lruCache{
		size:   size,
		lookup: make(map[string]*node),
	}
}

func (c *lruCache) get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	node, ok := c.lookup[key]
	if !ok {
		return nil, ok
	}
	c.moveToHead(node)
	return node.val, ok
}

func (c *lruCache) moveToHead(n *node) {
	if n == c.head {
		return
	}
	// detach
	if n.prev != nil {
		n.prev.next = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	}
	if c.tail == n {
		c.tail = n.prev
	}

	// attach at head
	n.next = c.head
	n.prev = nil
	if c.head != nil {
		c.head.prev = n
	}
	c.head = n
}

func (c *lruCache) put(key string, val any) {
	// it automaticlly put it fron of the linkenlist

	c.mu.Lock()
	defer c.mu.Unlock()
	if node, ok := c.lookup[key]; ok {
		node.val = val
		c.moveToHead(node)
		return
	}
	// remvoe the tail
	if c.size < c.len+1 {
		if c.tail != nil {
			prevTail := c.tail
			newTail := c.tail.prev
			if newTail == nil {
				c.tail = nil
				c.head = nil
			} else {
				newTail.next = nil
			}
			c.tail = newTail

			c.len -= 1
			delete(c.lookup, prevTail.key)
		}
	}
	// add tha vlue at the top
	Node := &node{key: key, val: val, next: c.head}
	if c.head != nil {
		c.head.prev = Node
	}
	if c.tail == nil {
		c.tail = Node
	}
	c.head = Node
	c.lookup[key] = Node
	c.len += 1
}
