package main

// Teaching notes:
// - Debugging lab: 047 blocking send ignores cancellation variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a cancelable context; cancel broadcasts shutdown through ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { ch <- 1; close(done); _ = ctx }() // BUG: send does not observe cancellation.
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("sent")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: blocked send after cancellation")
	}
}
