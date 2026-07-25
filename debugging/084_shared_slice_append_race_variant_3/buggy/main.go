package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"sync"
)

func main() {
	// Shared slice: appending to it from multiple goroutines is not safe without a mutex or single-owner goroutine.
	out := []int{}
	// WaitGroup only waits for goroutines; it does not protect shared memory.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		i := i
		wg.Add(1)
		// BUG: append mutates the slice header/backing array concurrently, causing a data race.
		go func() { defer wg.Done(); out = append(out, i) }()
	}
	wg.Wait()
	fmt.Println("BUG: race on slice append", len(out))
}
