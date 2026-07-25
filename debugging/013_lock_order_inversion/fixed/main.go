package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 013: Lock order inversion
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	var a, b sync.Mutex
	lockBoth := func() { a.Lock(); b.Lock(); b.Unlock(); a.Unlock() }
	lockBoth()
	lockBoth()
	fmt.Println("consistent lock order")
}
