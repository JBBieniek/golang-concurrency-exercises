package main

// Teaching notes:
// - Debugging lab: 062 receiver closes producer owned channel variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { defer close(ch); ch <- 1 }()
	fmt.Println(<-ch)
}
