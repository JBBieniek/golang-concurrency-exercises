package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"time"
)

func main() {
	out := make(chan int)
	for i := 0; i < 3; i++ {
		i := i
		go func() { time.Sleep(time.Duration(i) * 10 * time.Millisecond); out <- i }()
	}
	fmt.Println("first", <-out)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("BUG: losers may be blocked sending forever")
}
