package main

// Teaching notes:
// - Implementation lab: Lab 042: Lock-free Treiber stack with atomic pointer
// - Concepts: CAS, atomic.Pointer, lock-free stack.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync/atomic"
)

type node struct {
	val  int
	next *node
}
// Atomic operation: safe for simple counters/flags without a mutex, but avoid building clever protocols casually.
type Stack struct{ head atomic.Pointer[node] }

func (s *Stack) Push(v int) {
	n := &node{val: v}
	for {
		// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
		old := s.head.Load()
		n.next = old
		if s.head.CompareAndSwap(old, n) {
			return
		}
	}
}
func (s *Stack) Pop() (int, bool) {
	for {
		// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
		old := s.head.Load()
		if old == nil {
			return 0, false
		}
		if s.head.CompareAndSwap(old, old.next) {
			return old.val, true
		}
	}
}

func main() { var s Stack; s.Push(1); s.Push(2); fmt.Println(s.Pop()); fmt.Println(s.Pop()) }
