package main

// Teaching notes:
// - Debugging lab: 073 results channel never closed variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	results := make(chan int)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { defer close(results); results <- 1 }()
	// Range over a channel continues until that channel is closed and drained.
	for v := range results {
		fmt.Println(v)
	}
}
