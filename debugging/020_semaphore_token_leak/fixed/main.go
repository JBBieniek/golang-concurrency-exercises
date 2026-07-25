package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 020: Semaphore token leak
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	<-sem
	sem <- struct{}{}
	fmt.Println("acquired after release")
}
