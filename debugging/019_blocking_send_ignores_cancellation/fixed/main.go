package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 019: Blocking send ignores cancellation
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
)

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case ch <- 1:
		fmt.Println("sent")
	// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
	case <-ctx.Done():
		fmt.Println("canceled")
	}
}
