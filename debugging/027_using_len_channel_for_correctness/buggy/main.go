package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 027: Using len(channel) for correctness
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 1)
	if len(ch) == 0 { // BUG: not reliable synchronization in concurrent programs.
		ch <- 1
	}
	fmt.Println(<-ch)
}
