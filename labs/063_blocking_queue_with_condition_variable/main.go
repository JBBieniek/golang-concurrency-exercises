package main

// Teaching notes:
// - Implementation lab: Lab 063: Blocking queue with condition variable
// - Concepts: sync.Cond, blocking queue, condition predicate.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Queue struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu     sync.Mutex
	cond   *sync.Cond
	items  []int
	closed bool
}

// Cond lets goroutines wait for a condition on shared state. Wait must be used with the associated lock held.
func NewQueue() *Queue { q := &Queue{}; q.cond = sync.NewCond(&q.mu); return q }
func (q *Queue) Push(v int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, v)
	// Signal wakes one goroutine waiting on this condition.
	q.cond.Signal()
}
// Broadcast wakes all goroutines waiting on this condition.
func (q *Queue) Close() { q.mu.Lock(); defer q.mu.Unlock(); q.closed = true; q.cond.Broadcast() }
func (q *Queue) Pop() (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && !q.closed {
		// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
		q.cond.Wait()
	}
	if len(q.items) == 0 {
		return 0, false
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, true
}

func main() {
	q := NewQueue()
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(done)
		for {
			v, ok := q.Pop()
			if !ok {
				return
			}
			fmt.Println(v)
		}
	}()
	q.Push(1)
	q.Push(2)
	q.Close()
	<-done
}
