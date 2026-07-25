package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 026: First-result pattern leaks loser goroutines
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	for i := 0; i < 3; i++ {
		i := i
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { time.Sleep(time.Duration(i) * 10 * time.Millisecond); out <- i }()
	}
	fmt.Println("first", <-out)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("BUG: losers may be blocked sending forever")
}
