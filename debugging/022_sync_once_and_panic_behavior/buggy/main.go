package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 022: sync.Once and panic behavior
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	var once sync.Once
	for i := 0; i < 2; i++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("BUG: Once considered done after panic")
				}
			}()
			// Once guarantees one-time initialization even when many goroutines call it concurrently.
			once.Do(func() { panic("init failed") })
		}()
	}
}
