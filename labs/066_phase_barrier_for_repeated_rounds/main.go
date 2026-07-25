package main

// Teaching notes:
// - Implementation lab: Lab 066: Phase barrier for repeated rounds
// - Concepts: cyclic barrier, sync.Cond, phases.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Barrier struct {
	n, count, gen int
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu            sync.Mutex
	cond          *sync.Cond
}

// Cond lets goroutines wait for a condition on shared state. Wait must be used with the associated lock held.
func NewBarrier(n int) *Barrier { b := &Barrier{n: n}; b.cond = sync.NewCond(&b.mu); return b }
func (b *Barrier) Wait() {
	b.mu.Lock()
	defer b.mu.Unlock()
	g := b.gen
	b.count++
	if b.count == b.n {
		b.gen++
		b.count = 0
		// Broadcast wakes all goroutines waiting on this condition.
		b.cond.Broadcast()
		return
	}
	for g == b.gen {
		// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
		b.cond.Wait()
	}
}
func main() {
	b := NewBarrier(3)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		i := i
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); fmt.Println("before", i); b.Wait(); fmt.Println("after", i) }()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
}
