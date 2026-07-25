package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 016: Worker ignores context cancellation
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, done chan<- struct{}) {
	// Defer the close so consumers using range can stop cleanly after this producer returns.
	defer close(done)
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
	case <-ctx.Done():
		return
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(300 * time.Millisecond):
		return
	}
}
func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start work concurrently in a new goroutine. The caller continues immediately.
	go worker(ctx, done)
	cancel()
	<-done
	fmt.Println("stopped")
}
