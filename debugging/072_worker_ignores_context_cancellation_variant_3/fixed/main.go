package main

// Teaching notes:
// - Debugging lab: 072 worker ignores context cancellation variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, done chan<- struct{}) {
	// Defer close so receivers ranging over the channel can finish cleanly.
	defer close(done)
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	// Cancellation path: exit so this goroutine does not leak.
	case <-ctx.Done():
		return
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(300 * time.Millisecond):
		return
	}
}
func main() {
	// Create a cancelable context; cancel broadcasts shutdown through ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	go worker(ctx, done)
	cancel()
	<-done
	fmt.Println("stopped")
}
