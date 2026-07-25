package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 016: Worker ignores context cancellation
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, done chan<- struct{}) {
	_ = ctx
	time.Sleep(300 * time.Millisecond)
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(done)
}
func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start work concurrently in a new goroutine. The caller continues immediately.
	go worker(ctx, done)
	cancel()
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: worker ignored context")
	}
}
