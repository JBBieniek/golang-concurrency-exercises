package main

// Teaching notes:
// - Debugging lab: 044 worker ignores context cancellation variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, done chan<- struct{}) {
	_ = ctx
	time.Sleep(300 * time.Millisecond)
	// Close means no more sends. Usually the sending/owner goroutine closes the channel.
	close(done)
}
func main() {
	// Create a cancelable context; cancel broadcasts shutdown through ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	go worker(ctx, done)
	cancel()
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: worker ignored context")
	}
}
