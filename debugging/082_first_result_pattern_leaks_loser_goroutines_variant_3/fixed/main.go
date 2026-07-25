package main

// Teaching notes:
// - Debugging lab: 082 first result pattern leaks loser goroutines variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a cancelable context; cancel broadcasts shutdown through ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	out := make(chan int, 1)
	for i := 0; i < 3; i++ {
		i := i
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() {
			time.Sleep(time.Duration(i) * 10 * time.Millisecond)
			// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
			select {
			case out <- i:
				cancel()
			// Cancellation path: exit so this goroutine does not leak.
			case <-ctx.Done():
			}
		}()
	}
	fmt.Println("first", <-out)
}
