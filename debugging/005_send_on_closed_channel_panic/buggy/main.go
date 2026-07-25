package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 005: Send on closed channel panic
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(ch)
	ch <- 1 // BUG: send on closed channel panics.
}
