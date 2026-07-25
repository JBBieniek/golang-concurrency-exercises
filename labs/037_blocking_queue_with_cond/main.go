package main

// Teaching notes:
// - Implementation lab: Lab 037: Blocking queue with Cond
// - Concepts: blocking queue, sync.Cond, missing primitive.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type BlockingQueue struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu       sync.Mutex
	notEmpty *sync.Cond
	q        []int
	closed   bool
}

func NewBlockingQueue() *BlockingQueue {
	q := &BlockingQueue{}
	// Cond lets goroutines wait for a condition on shared state. Wait must be used with the associated lock held.
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}
func (q *BlockingQueue) Push(v int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.q = append(q.q, v)
	// Signal wakes one goroutine waiting on this condition.
	q.notEmpty.Signal()
}
func (q *BlockingQueue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	// Broadcast wakes all goroutines waiting on this condition.
	q.notEmpty.Broadcast()
}
func (q *BlockingQueue) Pop() (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.q) == 0 && !q.closed {
		// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
		q.notEmpty.Wait()
	}
	if len(q.q) == 0 {
		return 0, false
	}
	v := q.q[0]
	q.q = q.q[1:]
	return v, true
}
func main() {
	q := NewBlockingQueue()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { q.Push(1); q.Push(2); q.Close() }()
	for {
		v, ok := q.Pop()
		if !ok {
			break
		}
		fmt.Println(v)
	}
}
