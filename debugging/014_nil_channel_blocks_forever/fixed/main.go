package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 014: Nil channel blocks forever
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 1)
	ch <- 1
	fmt.Println(<-ch)
}
