package main

// Teaching notes:
// - Debugging lab: 053 busy loop caused by select default variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-ch:
		fmt.Println("received")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(20 * time.Millisecond):
		fmt.Println("no busy spin")
	}
}
