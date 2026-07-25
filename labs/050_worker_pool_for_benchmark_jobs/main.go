package main

// Teaching notes:
// - Implementation lab: Lab 050: Worker pool for benchmark jobs
// - Concepts: worker pool, jobs channel, results channel.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	jobs := []int{1, 2, 3, 4, 5, 6}
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	jobCh := make(chan int)
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	resultCh := make(chan int)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup

	for w := 0; w < 3; w++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func(id int) {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			// Range over a channel receives values until the channel is closed and drained.
			for job := range jobCh {
				resultCh <- job * job
			}
		}(w)
	}

	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(jobCh)
		// Range over a channel receives values until the channel is closed and drained.
		for _, job := range jobs {
			jobCh <- job
		}
	}()

	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Wait blocks until all registered goroutines have called Done.
		wg.Wait()
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(resultCh)
	}()

	// Range over a channel receives values until the channel is closed and drained.
	for r := range resultCh {
		fmt.Println(r)
	}
}
