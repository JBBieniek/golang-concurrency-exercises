package main

// Teaching notes:
// - Implementation lab: Lab 051: Ordered results for concurrent API calls
// - Concepts: worker pool, ordering, index correlation.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Job struct{ Index, Value int }
type Result struct{ Index, Value int }

func main() {
	input := []int{5, 1, 4, 2, 3}
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	jobs := make(chan Job)
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	results := make(chan Result)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			// Range over a channel receives values until the channel is closed and drained.
			for job := range jobs {
				results <- Result{Index: job.Index, Value: job.Value * job.Value}
			}
		}()
	}

	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(jobs)
		// Range over a channel receives values until the channel is closed and drained.
		for i, v := range input {
			jobs <- Job{i, v}
		}
	}()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(results) }()

	out := make([]int, len(input))
	// Range over a channel receives values until the channel is closed and drained.
	for r := range results {
		out[r.Index] = r.Value
	}
	fmt.Println(out)
}
