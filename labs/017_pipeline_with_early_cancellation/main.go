package main

// Teaching notes:
// - Implementation lab: Lab 017: Pipeline with early cancellation
// - Concepts: pipeline, context, cancellation.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
)

func gen(ctx context.Context, nums ...int) <-chan int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		// Range over a channel receives values until the channel is closed and drained.
		for _, n := range nums {
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
			case <-ctx.Done():
				return
			case out <- n:
			}
		}
	}()
	return out
}

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Always call cancel when the operation is done; it releases timer/resources and wakes child goroutines.
	defer cancel()
	ch := gen(ctx, 1, 2, 3, 4, 5, 6)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	cancel()
	// Range over a channel receives values until the channel is closed and drained.
	for v := range ch {
		fmt.Println("drained", v)
	}
	fmt.Println("stopped early")
}
