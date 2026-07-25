package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 026: First-result pattern leaks loser goroutines
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	out := make(chan int, 1)
	for i := 0; i < 3; i++ {
		i := i
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			time.Sleep(time.Duration(i) * 10 * time.Millisecond)
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			case out <- i:
				cancel()
			// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
			case <-ctx.Done():
			}
		}()
	}
	fmt.Println("first", <-out)
}
