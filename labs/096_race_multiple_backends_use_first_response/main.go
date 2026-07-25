package main

// Teaching notes:
// - Implementation lab: Lab 096: Race multiple backends, use first response
// - Concepts: race pattern, first success, cancellation.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func try(ctx context.Context, id int, delay time.Duration, ok bool) (string, bool) {
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
	case <-ctx.Done():
		return "", false
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(delay):
	}
	if !ok {
		return "", false
	}
	return fmt.Sprintf("winner-%d", id), true
}

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Always call cancel when the operation is done; it releases timer/resources and wakes child goroutines.
	defer cancel()
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	out := make(chan string, 1)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	specs := []struct {
		delay time.Duration
		ok    bool
	}{{200 * time.Millisecond, false}, {80 * time.Millisecond, true}, {120 * time.Millisecond, true}}
	// Range over a channel receives values until the channel is closed and drained.
	for i, s := range specs {
		i, s := i, s
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			if v, ok := try(ctx, i, s.delay, s.ok); ok {
				// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
				select {
				case out <- v:
					cancel()
				default:
				}
			}
		}()
	}
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(out) }()
	fmt.Println(<-out)
}
