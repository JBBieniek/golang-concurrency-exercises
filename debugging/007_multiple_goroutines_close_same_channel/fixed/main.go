package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 007: Multiple goroutines close same channel
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	var once sync.Once
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	safeClose := func() { once.Do(func() { close(ch) }) }
	safeClose()
	safeClose()
	fmt.Println("closed exactly once")
}
