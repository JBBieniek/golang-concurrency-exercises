package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 006: Receiver closes producer-owned channel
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
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { close(ch) }() // BUG: receiver/non-owner closes producer channel.
	ch <- 1
}
