package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	done := make(chan struct{})
	go func() {
		for i := 0; i < 2; i++ {
			mu.Lock()
			defer mu.Unlock() // BUG: unlock delayed until function return, second iteration blocks.
			fmt.Println(i)
		}
		close(done)
	}()
	select {
	case <-done:
		fmt.Println("done")
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: deadlock due to defer in loop")
	}
}
