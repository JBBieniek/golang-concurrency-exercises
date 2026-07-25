package main

// Teaching notes:
// - Debugging lab: 048 semaphore token leak variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	<-sem
	sem <- struct{}{}
	fmt.Println("acquired after release")
}
