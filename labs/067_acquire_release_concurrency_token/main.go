package main

// Teaching notes:
// - Implementation lab: Lab 067: Acquire/release concurrency token
// - Concepts: semaphore, custom primitive, Acquire Release.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Semaphore struct{ ch chan struct{} }

// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
func NewSemaphore(n int) *Semaphore { return &Semaphore{ch: make(chan struct{}, n)} }
func (s *Semaphore) Acquire()       { s.ch <- struct{}{} }
func (s *Semaphore) Release()       { <-s.ch }

func main() {
	sem := NewSemaphore(2)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		i := i
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); sem.Acquire(); defer sem.Release(); fmt.Println("work", i) }()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
}
