package main

// Teaching notes:
// - Debugging lab: 047 blocking send ignores cancellation variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
)

func main() {
	// Create a cancelable context; cancel broadcasts shutdown through ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case ch <- 1:
		fmt.Println("sent")
	// Cancellation path: exit so this goroutine does not leak.
	case <-ctx.Done():
		fmt.Println("canceled")
	}
}
