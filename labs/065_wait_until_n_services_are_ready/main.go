package main

// Teaching notes:
// - Implementation lab: Lab 065: Wait until N services are ready
// - Concepts: countdown latch, one-shot synchronization.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Latch struct {
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	once sync.Once
	done chan struct{}
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu   sync.Mutex
	n    int
}

func NewLatch(n int) *Latch { return &Latch{n: n, done: make(chan struct{})} }
func (l *Latch) Done() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.n > 0 {
		l.n--
		if l.n == 0 {
			// Once guarantees one-time initialization even when many goroutines call it concurrently.
			l.once.Do(func() { close(l.done) })
		}
	}
}
func (l *Latch) Wait() { <-l.done }

func main() {
	l := NewLatch(3)
	for i := 0; i < 3; i++ {
		// Start work concurrently in a new goroutine. The caller continues immediately.
		go l.Done()
	}
	// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
	l.Wait()
	fmt.Println("all counted down")
}
