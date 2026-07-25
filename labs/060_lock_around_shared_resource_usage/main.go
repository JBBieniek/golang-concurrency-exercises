package main

// Teaching notes:
// - Implementation lab: Lab 060: Lock around shared resource usage
// - Concepts: mutex, shared state, critical section.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Counter struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc()       { c.mu.Lock(); c.n++; c.mu.Unlock() }
func (c *Counter) Value() int { c.mu.Lock(); defer c.mu.Unlock(); return c.n }

func main() {
	var c Counter
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); c.Inc() }()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println(c.Value())
}
