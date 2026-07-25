package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import "fmt"

func main() {
	ch := make(chan int)
	go func() { defer close(ch); ch <- 1 }()
	fmt.Println(<-ch)
}
