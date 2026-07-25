package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 022: sync.Once and panic behavior
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	var once sync.Once
	var initErr error
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	once.Do(func() { initErr = fmt.Errorf("return error instead of panic") })
	fmt.Println(initErr)
}
