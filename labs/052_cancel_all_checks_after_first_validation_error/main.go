package main

// Teaching notes:
// - Implementation lab: Lab 052: Cancel all checks after first validation error
// - Concepts: fail-fast, context cancellation, worker pool.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Result struct {
	V   int
	Err error
}

func process(ctx context.Context, x int) (int, error) {
	if x == 4 {
		return 0, errors.New("bad job")
	}
	return x * x, nil
}

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Always call cancel when the operation is done; it releases timer/resources and wakes child goroutines.
	defer cancel()
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	jobs := make(chan int)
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
			for j := range jobs {
				v, err := process(ctx, j)
				if err != nil {
					cancel()
				}
				// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
				select {
				case results <- Result{v, err}:
				// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(jobs)
		// Range over a channel receives values until the channel is closed and drained.
		for _, j := range []int{1, 2, 3, 4, 5} {
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			case jobs <- j:
			// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
			case <-ctx.Done():
				return
			}
		}
	}()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(results) }()
	// Range over a channel receives values until the channel is closed and drained.
	for r := range results {
		if r.Err != nil {
			fmt.Println("error", r.Err)
			return
		}
		fmt.Println(r.V)
	}
}
