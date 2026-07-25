package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 018: Results channel closed too early
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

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
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	results := make(chan int)
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(results) // BUG: worker will send after close.
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { results <- 1 }()
	time.Sleep(50 * time.Millisecond)
}
