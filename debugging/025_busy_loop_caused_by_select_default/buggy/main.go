package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 025: Busy loop caused by select default
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	count := 0
	deadline := time.After(20 * time.Millisecond)
	for {
		// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
		select {
		case <-ch:
		case <-deadline:
			fmt.Println("BUG: busy loop iterations", count)
			return
		default:
			count++
		}
	}
}
