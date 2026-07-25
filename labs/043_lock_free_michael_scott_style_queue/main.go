package main

// Teaching notes:
// - Implementation lab: Lab 043: Lock-free Michael-Scott style queue
// - Concepts: CAS, atomic.Pointer, lock-free queue.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync/atomic"
)

type node struct {
	val  int
	// Atomic operation: safe for simple counters/flags without a mutex, but avoid building clever protocols casually.
	next atomic.Pointer[node]
}
// Atomic operation: safe for simple counters/flags without a mutex, but avoid building clever protocols casually.
type Queue struct{ head, tail atomic.Pointer[node] }

func NewQueue() *Queue {
	dummy := &node{}
	q := &Queue{}
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	q.head.Store(dummy)
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	q.tail.Store(dummy)
	return q
}
func (q *Queue) Enq(v int) {
	n := &node{val: v}
	for {
		// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
		tail := q.tail.Load()
		next := tail.next.Load()
		if tail == q.tail.Load() {
			if next == nil {
				if tail.next.CompareAndSwap(nil, n) {
					q.tail.CompareAndSwap(tail, n)
					return
				}
			} else {
				q.tail.CompareAndSwap(tail, next)
			}
		}
	}
}
func (q *Queue) Deq() (int, bool) {
	for {
		head := q.head.Load()
		tail := q.tail.Load()
		next := head.next.Load()
		if head == q.head.Load() {
			if next == nil {
				return 0, false
			}
			if head == tail {
				q.tail.CompareAndSwap(tail, next)
				continue
			}
			if q.head.CompareAndSwap(head, next) {
				return next.val, true
			}
		}
	}
}

func main() {
	q := NewQueue()
	q.Enq(10)
	q.Enq(20)
	fmt.Println(q.Deq())
	fmt.Println(q.Deq())
	fmt.Println(q.Deq())
}
