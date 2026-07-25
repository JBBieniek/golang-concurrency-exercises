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
	// Plain Go maps are not safe for concurrent writes. Use a mutex, sync.Map, or single-owner goroutine.
	m := map[int]int{}
	// WaitGroup waits for the writers but does not serialize access to the map.
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		i := i
		wg.Add(1)
		// BUG: many goroutines write to the same map concurrently. This can panic and is a data race.
		go func() { defer wg.Done(); m[i] = i }()
	}
	wg.Wait()
	fmt.Println("BUG: concurrent map writes may panic or race", len(m))
}
