package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 004: Range over channel that is never closed
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(ch)
	// Range over a channel receives values until the channel is closed and drained.
	for v := range ch {
		fmt.Println(v)
	}
}
