package main

// Teaching notes:
// - Debugging lab: 046 results channel closed too early variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	results := make(chan int)
	// Close means no more sends. Usually the sending/owner goroutine closes the channel.
	close(results) // BUG: worker will send after close.
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { results <- 1 }()
	time.Sleep(50 * time.Millisecond)
}
