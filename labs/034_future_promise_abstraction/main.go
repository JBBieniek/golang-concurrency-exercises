package main

// Teaching notes:
// - Implementation lab: Lab 034: Future / promise abstraction
// - Concepts: future, promise, async result.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

type Future[T any] struct {
	done chan struct{}
	val  T
	err  error
}

func Async[T any](fn func() (T, error)) *Future[T] {
	f := &Future[T]{done: make(chan struct{})}
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { defer close(f.done); f.val, f.err = fn() }()
	return f
}
func (f *Future[T]) Await() (T, error) { <-f.done; return f.val, f.err }

func main() {
	f := Async(func() (int, error) { return 42, nil })
	v, err := f.Await()
	fmt.Println(v, err)
}
