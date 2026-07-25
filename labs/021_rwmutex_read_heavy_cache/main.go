package main

// Teaching notes:
// - Implementation lab: Lab 021: RWMutex read-heavy cache
// - Concepts: RWMutex, read-heavy data, cache.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Cache struct {
	// RWMutex allows many readers or one writer. Use it only when read-heavy access actually benefits from it.
	mu sync.RWMutex
	m  map[string]int
}

func NewCache() *Cache { return &Cache{m: map[string]int{}} }
func (c *Cache) Get(k string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	return v, ok
}
func (c *Cache) Set(k string, v int) { c.mu.Lock(); defer c.mu.Unlock(); c.m[k] = v }

func main() {
	c := NewCache()
	c.Set("gpu0", 8)
	v, _ := c.Get("gpu0")
	fmt.Println(v)
}
